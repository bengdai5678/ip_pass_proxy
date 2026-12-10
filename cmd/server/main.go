// Command server runs the Unicorn Proxy workspace.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"unicornproxy/internal/api"
	"unicornproxy/internal/config"
	"unicornproxy/internal/core"
	"unicornproxy/internal/relay"
	"unicornproxy/internal/store"
)

func main() {
	cfg := config.Load()

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer st.Close()

	settings, err := st.GetSettings()
	if err != nil {
		log.Fatalf("读取设置失败: %v", err)
	}
	// Environment defaults only fill fields that have not been saved from the
	// workspace. Otherwise a restart would overwrite an administrator's change.
	if cfg.PublicHost != "" && settings.PublicHost == "" {
		settings.PublicHost = cfg.PublicHost
	}
	// Keep the configured default until the workspace has stored its own port.
	if cfg.SharedPort != 0 && !settings.SharedPortConfigured {
		settings.SharedPort = cfg.SharedPort
		settings.SharedPortConfigured = true
	}
	if settings.IndividualPortIdleMinutes == 0 {
		settings.IndividualPortIdleMinutes = cfg.IdleMinutes
	}
	if settings.IndividualPortLimitPerUser == 0 {
		settings.IndividualPortLimitPerUser = cfg.PerUserLimit
	}
	if !settings.RegistrationConfigured {
		settings.RegistrationEnabled = cfg.AllowRegistration
	}
	if err := st.SaveSettings(settings); err != nil {
		log.Fatalf("写入设置失败: %v", err)
	}

	resolver := &resolver{store: st}
	forwarder := core.New(resolver, cfg.UpstreamTimeout)
	// Active dedicated ports must not be reclaimed by the idle sweep.
	forwarder.SetTouchHandler(func(port int) { _ = st.TouchPort(port) })
	forwarder.SetRouter(relay.New(st, cfg.UpstreamTimeout))

	// Reopen the dedicated ports persisted in the database.
	proxies, err := st.ListProxies("", true)
	if err != nil {
		log.Fatalf("读取代理失败: %v", err)
	}
	for _, p := range proxies {
		if p.LocalPort != nil && p.Enabled {
			if err := forwarder.AddIndividual(*p.LocalPort, p.ID); err != nil {
				log.Printf("恢复独立端口 %d 失败: %v", *p.LocalPort, err)
			}
		}
	}

	// The old process may take a moment to release this address during restart.
	webListener, err := listenWithRetry(cfg.Addr, 30*time.Second)
	if err != nil {
		log.Fatalf("监听工作台端口失败: %v", err)
	}
	webPort := webListener.Addr().(*net.TCPAddr).Port

	// The management UI and proxy listener need separate ports. If they match,
	// keep the UI available and report that the proxy listener was skipped.
	if settings.SharedPort == webPort {
		log.Printf("共享代理端口 %d 与工作台端口相同，跳过独立监听", settings.SharedPort)
	} else if err := forwarder.Listen(settings.SharedPort); err != nil {
		log.Printf("启动共享转发端口失败: %v", err)
	} else {
		log.Printf("共享代理入口已监听 :%d", settings.SharedPort)
	}

	go reclaimIdlePorts(st, forwarder, settings.IndividualPortIdleMinutes)

	server := api.New(cfg, st, forwarder)
	httpServer := &http.Server{
		Handler:           server.Handler(),
		ReadHeaderTimeout: 30 * time.Second,
		IdleTimeout:       120 * time.Second,
		// No WriteTimeout — CONNECT tunnels are long-lived and would be killed.
	}

	go func() {
		log.Printf("工作台已启动: %s", webListener.Addr())
		if err := httpServer.Serve(webListener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP 服务退出: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("正在关闭…")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	_ = forwarder.Close()
	log.Println("已退出。")
}

// listenWithRetry binds addr, retrying briefly so that a predecessor process
// that is still releasing the port does not make the new one exit.
func listenWithRetry(addr string, budget time.Duration) (net.Listener, error) {
	deadline := time.Now().Add(budget)
	for {
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			return ln, nil
		}
		if time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// resolver maps endpoint credentials to their upstream proxy.
type resolver struct {
	store *store.Store
}

// Resolve returns the upstream for a set of endpoint credentials.
func (r *resolver) Resolve(endpointUsername, endpointPassword string) (*store.Proxy, error) {
	proxy, err := r.store.GetProxyByEndpointUsername(endpointUsername)
	if err != nil {
		return nil, err
	}
	if proxy == nil {
		return nil, nil
	}
	if !proxy.Enabled {
		return nil, nil
	}
	if proxy.EndpointPassword != endpointPassword {
		return nil, nil
	}
	user, err := r.store.GetUserByID(proxy.UserID)
	if err != nil {
		return nil, err
	}
	if user != nil && !user.Enabled {
		return nil, nil
	}
	if user != nil && user.Role != "admin" {
		if !user.AccessEnabled {
			return nil, nil
		}
		if !user.AccessPermanent && user.AccessExpiresAt != nil && time.Now().After(*user.AccessExpiresAt) {
			return nil, nil
		}
	}
	return proxy, nil
}

// Touch records the transferred volume for a proxy and its owner.
func (r *resolver) Touch(proxyID string, bytes int64) {
	r.store.AddProxyTraffic(proxyID, bytes)
	if proxy, err := r.store.GetProxy(proxyID); err == nil && proxy != nil {
		r.store.AddUserTraffic(proxy.UserID, bytes)
	}
}

// reclaimIdlePorts releases individual ports that stayed unused for too long.
//
// Read the idle limit on each sweep so settings changes take effect at runtime.
func reclaimIdlePorts(st *store.Store, forwarder *core.Forwarder, idleMinutes int) {
	if idleMinutes <= 0 {
		idleMinutes = 60
	}
	ticker := time.NewTicker(time.Duration(1) * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		settings, err := st.GetSettings()
		if err != nil {
			continue
		}
		current := settings.IndividualPortIdleMinutes
		if current <= 0 {
			current = idleMinutes
		}
		ports, err := st.ListPorts()
		if err != nil {
			continue
		}
		cutoff := time.Now().Add(-time.Duration(current) * time.Minute)
		for _, entry := range ports {
			if entry.ReleasedAt != nil || entry.Fixed {
				continue
			}
			if entry.LastUsedAt == nil || entry.LastUsedAt.After(cutoff) {
				continue
			}
			// Let existing connections finish before releasing the port.
			if forwarder.ActiveConnections(entry.Port) > 0 {
				continue
			}
			if proxy, err := st.GetProxy(entry.ProxyID); err == nil && proxy != nil {
				proxy.LocalPort = nil
				proxy.PortReleasedAt = timePtr(time.Now())
				proxy.EndpointMode = "shared"
				proxy.FixedPort = false
				// Update only the port fields; the full record may have changed
				// since this sweep read it.
				_ = st.UpdateProxyPort(proxy.ID, proxy.LocalPort, proxy.EndpointMode,
					proxy.PortAllocatedAt, proxy.PortLastUsedAt, proxy.PortReleasedAt,
					proxy.PortError, proxy.FixedPort)
			}
			_ = st.ReleasePort(entry.Port)
			forwarder.RemoveIndividual(entry.Port)
			log.Printf("已回收空闲独立端口 %d", entry.Port)
		}
	}
}

// timePtr returns a pointer to the given time.
func timePtr(t time.Time) *time.Time { return &t }
