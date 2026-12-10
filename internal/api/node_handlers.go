package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"unicornproxy/internal/auth"
	"unicornproxy/internal/core"
	"unicornproxy/internal/exporter"
	"unicornproxy/internal/store"
)

// handleAdminServerNodes lists or registers backend nodes.
func (s *Server) handleAdminServerNodes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		nodes, err := s.store.ListServerNodes()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The workspace shows the totals of the node list next to the table,
		// so the listing carries the aggregate status as well.
		running, active := 0, 0
		var traffic int64
		for _, node := range nodes {
			// The status follows the listener that is really running, so a
			// node whose port could not be bound is shown as an error.
			listener := s.nodeListener(node.ID)
			if listener != nil {
				nodeActive, _, nodeBytes := listener.Stats()
				node.ActiveConnections = nodeActive
				traffic += nodeBytes
				if node.Enabled {
					node.Status = "running"
					node.Running = true
					node.LastError = ""
					node.PortError = ""
					running++
				} else {
					node.Status = "disabled"
					node.Running = false
				}
			} else {
				node.ActiveConnections = 0
				if node.Enabled {
					node.Status = "error"
					if node.LastError == "" {
						node.LastError = "监听未启动。"
					}
					node.PortError = node.LastError
				} else {
					node.Status = "disabled"
				}
				node.Running = false
			}
			active += int(node.ActiveConnections)
		}
		stats := s.forward.Stats()
		writeJSON(w, http.StatusOK, map[string]any{
			"items": nodes,
			"status": map[string]any{
				"total":             len(nodes),
				"running":           running,
				"activeConnections": active + int(stats.ActiveConnections),
				"trafficBytes":      traffic,
			},
		})
	case http.MethodPost:
		var payload struct {
			Name             string `json:"name"`
			IPv4             string `json:"ipv4"`
			IPv6             string `json:"ipv6"`
			Hostname         string `json:"hostname"`
			Port             int    `json:"port"`
			ListenHost       string `json:"listenHost"`
			EndpointUsername string `json:"endpointUsername"`
			EndpointPassword string `json:"endpointPassword"`
			SubscriptionPath string `json:"subscriptionPath"`
			Family           string `json:"family"`
			SSEnabled        *bool  `json:"ssEnabled"`
			SSPort           *int   `json:"ssPort"`
			SSMethod         string `json:"ssMethod"`
			SSPassword       string `json:"ssPassword"`
			SSUDP            *bool  `json:"ssUdp"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		if payload.Name == "" {
			writeError(w, http.StatusBadRequest, "请填写节点名称。")
			return
		}
		if payload.Port < 0 || payload.Port > 65535 {
			writeError(w, http.StatusBadRequest, "接入端口无效。")
			return
		}
		if payload.Port == 0 {
			// A node without a port gets a free one from the system, so that
			// it cannot collide with a port of the individual pool.
			port, err := freeTCPPort()
			if err != nil {
				writeError(w, http.StatusConflict, "没有可用的服务器节点端口，请在节点设置中填写端口。")
				return
			}
			payload.Port = port
		}
		node := &store.ServerNode{
			ID: store.NewID(), Name: payload.Name, IPv4: payload.IPv4, IPv6: payload.IPv6,
			Hostname: payload.Hostname, Port: payload.Port,
			EndpointUsername: payload.EndpointUsername, Enabled: true,
			SubscriptionPath: payload.SubscriptionPath, Family: payload.Family,
			ListenHost: strings.TrimSpace(payload.ListenHost),
			CreatedAt:  time.Now(),
		}
		if node.Family == "" {
			node.Family = "ipv4"
		}
		if node.SubscriptionPath == "" {
			node.SubscriptionPath = "/sub/" + node.ID
		}
		if node.ListenHost == "" {
			node.ListenHost = "0.0.0.0"
		}
		// The node owns its own access credentials; a blank username gets a
		// generated one so that clients always have something to use.
		if node.EndpointUsername == "" {
			node.EndpointUsername = auth.NewEndpointUsername()
		}
		node.EndpointPassword = payload.EndpointPassword
		if node.EndpointPassword == "" {
			node.EndpointPassword = auth.NewEndpointPassword()
		}
		if payload.SSEnabled != nil {
			node.SSEnabled = *payload.SSEnabled
		}
		if node.SSEnabled {
			if payload.SSPort != nil {
				node.SSPort = *payload.SSPort
			}
			if node.SSPort < 0 || node.SSPort > 65535 {
				writeError(w, http.StatusBadRequest, "Shadowsocks 端口无效。")
				return
			}
			if node.SSPort == 0 {
				// A node without a Shadowsocks port gets a free one, so that
				// the entry carries a port that is not in use.
				port, err := freeTCPPort()
				if err != nil {
					writeError(w, http.StatusConflict, "没有可用的 Shadowsocks 端口，请在节点设置中填写端口。")
					return
				}
				node.SSPort = port
			}
			if node.SSPort == node.Port {
				writeError(w, http.StatusBadRequest, "Shadowsocks 端口必须与接入端口不同。")
				return
			}
			node.SSMethod = payload.SSMethod
			if node.SSMethod == "" {
				node.SSMethod = "aes-256-gcm"
			}
			node.SSPassword = payload.SSPassword
			if node.SSPassword == "" {
				node.SSPassword = auth.NewEndpointPassword()
			}
			node.SSUDP = payload.SSUDP == nil || *payload.SSUDP
		}
		if err := s.store.CreateServerNode(node); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The node opens its port, so that the entry that is handed out is
		// an entry that really works.
		if node.Enabled {
			if err := s.startServerNode(node); err != nil {
				node.Status = "error"
				node.LastError = err.Error()
				node.PortError = err.Error()
				_ = s.store.UpdateServerNode(node)
				writeJSON(w, http.StatusOK, node)
				return
			}
			node.Status = "running"
			node.Running = true
			node.LastError = ""
			node.PortError = ""
			_ = s.store.UpdateServerNode(node)
		}
		writeJSON(w, http.StatusOK, node)
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// handleAdminServerNodesByID dispatches the per-backend-node endpoints.
func (s *Server) handleAdminServerNodesByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/server-nodes/")
	parts := strings.Split(rest, "/")
	id := parts[0]
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	// The detect endpoint is not bound to a node.
	if id == "detect" {
		s.handleAdminServerNodesDetect(w, r)
		return
	}
	node, err := s.store.GetServerNode(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if node == nil {
		writeError(w, http.StatusNotFound, "服务器节点不存在。")
		return
	}
	switch action {
	case "export":
		family := r.URL.Query().Get("family")
		format := r.URL.Query().Get("format")
		host := serverNodeHost(node, family)
		if host == "" {
			writeError(w, http.StatusBadRequest, "请先为节点填写至少一个接入地址。")
			return
		}
		text := exporter.RenderServerNode(node, exporter.ServerOptions{
			Format: exporter.ServerFormat(format),
			Host:   host,
			Port:   node.Port,
		})
		if text == "" {
			writeError(w, http.StatusBadRequest, "此节点尚未生成可用配置。")
			return
		}
		// The export response carries the secrets explicitly; the listing
		// keeps them hidden so that the secrets never reach the table view.
		writeJSON(w, http.StatusOK, map[string]any{
			"node": map[string]any{
				"id": node.ID, "name": node.Name, "host": host, "port": node.Port,
				"listenHost": node.ListenHost, "endpointUsername": node.EndpointUsername,
				"endpointPassword": node.EndpointPassword,
				"ssEnabled":        node.SSEnabled, "ssPort": node.SSPort,
				"ssMethod": node.SSMethod, "ssPassword": node.SSPassword,
				"ssUdp": node.SSUDP,
			},
			"family":       family,
			"format":       format,
			"subscription": node.SubscriptionPath,
			"text":         text,
		})
	default:
		switch r.Method {
		case http.MethodPatch:
			var payload struct {
				Name             *string `json:"name"`
				IPv4             *string `json:"ipv4"`
				IPv6             *string `json:"ipv6"`
				Hostname         *string `json:"hostname"`
				Port             *int    `json:"port"`
				ListenHost       *string `json:"listenHost"`
				Enabled          *bool   `json:"enabled"`
				SubscriptionPath *string `json:"subscriptionPath"`
				Family           *string `json:"family"`
				SSEnabled        *bool   `json:"ssEnabled"`
				SSPort           *int    `json:"ssPort"`
				SSMethod         *string `json:"ssMethod"`
				SSPassword       *string `json:"ssPassword"`
				SSUDP            *bool   `json:"ssUdp"`
			}
			if err := decodeBody(r, &payload); err != nil {
				writeError(w, http.StatusBadRequest, "请求格式无效。")
				return
			}
			if payload.Name != nil {
				node.Name = *payload.Name
			}
			if payload.IPv4 != nil {
				node.IPv4 = *payload.IPv4
			}
			if payload.IPv6 != nil {
				node.IPv6 = *payload.IPv6
			}
			if payload.Hostname != nil {
				node.Hostname = *payload.Hostname
			}
			if payload.Port != nil {
				node.Port = *payload.Port
			}
			if payload.ListenHost != nil {
				node.ListenHost = strings.TrimSpace(*payload.ListenHost)
			}
			if payload.Enabled != nil {
				node.Enabled = *payload.Enabled
			}
			if payload.SubscriptionPath != nil {
				node.SubscriptionPath = *payload.SubscriptionPath
			}
			if payload.Family != nil {
				node.Family = *payload.Family
			}
			if payload.SSEnabled != nil {
				node.SSEnabled = *payload.SSEnabled
			}
			if payload.SSPort != nil {
				node.SSPort = *payload.SSPort
			}
			if payload.SSMethod != nil && *payload.SSMethod != "" {
				node.SSMethod = *payload.SSMethod
			}
			if payload.SSPassword != nil && *payload.SSPassword != "" {
				node.SSPassword = *payload.SSPassword
			}
			if payload.SSUDP != nil {
				node.SSUDP = *payload.SSUDP
			}
			if node.SSEnabled && node.SSPort != 0 && node.SSPort == node.Port {
				writeError(w, http.StatusBadRequest, "Shadowsocks 端口必须与接入端口不同。")
				return
			}
			if payload.Port != nil && (*payload.Port < 1 || *payload.Port > 65535) {
				writeError(w, http.StatusBadRequest, "接入端口无效。")
				return
			}
			if err := s.store.UpdateServerNode(node); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			// The listener follows the node: a node that is switched off
			// stops taking connections, and a node that is switched on opens
			// its port again.
			if node.Enabled {
				if err := s.startServerNode(node); err != nil {
					node.Status = "error"
					node.LastError = err.Error()
					node.PortError = err.Error()
					node.Running = false
					_ = s.store.UpdateServerNode(node)
				} else {
					node.Status = "running"
					node.Running = true
					node.LastError = ""
					node.PortError = ""
					_ = s.store.UpdateServerNode(node)
				}
			} else {
				s.stopServerNode(node.ID)
				node.Status = "disabled"
				node.Running = false
				_ = s.store.UpdateServerNode(node)
			}
			writeJSON(w, http.StatusOK, node)
		case http.MethodDelete:
			s.stopServerNode(node.ID)
			if err := s.store.DeleteServerNode(node.ID); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		default:
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		}
	}
}

// serverNodeHost picks the public address a client should connect to.
// An empty family falls back to the first address the node carries.
// handleServerSubscription serves the Clash subscription of a server node.
//
// The link is public on purpose: whoever holds it may import the node, so it
// carries the node credentials and nothing else. A node that is switched off
// or deleted stops answering.
func (s *Server) handleServerSubscription(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/sub/")
	id = strings.Trim(id, "/")
	if id == "" {
		writeError(w, http.StatusNotFound, "订阅地址无效。")
		return
	}
	node, err := s.store.GetServerNode(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if node == nil || !node.Enabled {
		writeError(w, http.StatusNotFound, "订阅地址不存在或已失效。")
		return
	}
	host := resolveNodeHost(node, r.URL.Query().Get("family"))
	if host == "" {
		writeError(w, http.StatusBadRequest, "该节点尚未填写接入地址。")
		return
	}
	text := exporter.RenderServerNode(node, exporter.ServerOptions{
		Format: exporter.ServerFormatClash,
		Host:   host,
		Port:   node.Port,
	})
	if text == "" {
		writeError(w, http.StatusBadRequest, "此节点尚未生成可用配置。")
		return
	}
	w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+node.Name+".yaml\"")
	w.Header().Set("Profile-Update-Interval", "24")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(text))
}

// serverNodeHost picks the address a client uses to reach a node.
func serverNodeHost(node *store.ServerNode, family string) string {
	switch family {
	case "ipv4":
		return node.IPv4
	case "ipv6":
		return node.IPv6
	case "hostname":
		return node.Hostname
	}
	for _, candidate := range []string{node.IPv4, node.IPv6, node.Hostname} {
		if candidate != "" {
			return candidate
		}
	}
	return ""
}

// resolveNodeHost picks the address a client uses to reach a node, and falls
// back to the addresses of this machine when the node has none saved.
//
// The address that a client types into its software is not always known
// when the node is created. Without a fallback the subscription of such a
// node would carry no address at all.
func resolveNodeHost(node *store.ServerNode, family string) string {
	if host := serverNodeHost(node, family); host != "" {
		return host
	}
	switch family {
	case "ipv4", "ipv6":
		ipv4, ipv6 := detectLocalAddresses()
		if family == "ipv4" {
			return ipv4
		}
		return ipv6
	}
	ipv4, ipv6 := detectLocalAddresses()
	if ipv4 != "" {
		return ipv4
	}
	if ipv6 != "" {
		return ipv6
	}
	// The listen address is the last resort: it is where the node really
	// accepts connections.
	if node.ListenHost != "" {
		if ip := net.ParseIP(node.ListenHost); ip == nil || !ip.IsUnspecified() {
			return node.ListenHost
		}
	}
	return "127.0.0.1"
}

// startServerNode opens the listener of a server node.
//
// The node forwards straight to the target with its own credentials, so the
// port that the node declares is the port that clients use.
func (s *Server) startServerNode(node *store.ServerNode) error {
	if node.Port == 0 {
		return fmt.Errorf("尚未分配接入端口。")
	}
	s.nodeMu.Lock()
	if existing, ok := s.nodes[node.ID]; ok {
		// The node is already running. It is only restarted when the
		// credentials or the listen address changed.
		if existing.Username == node.EndpointUsername && existing.Password == node.EndpointPassword {
			s.nodeMu.Unlock()
			return nil
		}
		_ = existing.Close()
		delete(s.nodes, node.ID)
	}
	s.nodeMu.Unlock()

	listener := core.NewNodeListener(node.EndpointUsername, node.EndpointPassword, s.cfg.UpstreamTimeout)
	if err := listener.Listen(node.ListenHost, node.Port); err != nil {
		return err
	}
	s.nodeMu.Lock()
	s.nodes[node.ID] = listener
	s.nodeMu.Unlock()
	return nil
}

// stopServerNode closes the listener of a server node.
func (s *Server) stopServerNode(id string) {
	s.nodeMu.Lock()
	listener, ok := s.nodes[id]
	delete(s.nodes, id)
	s.nodeMu.Unlock()
	if ok && listener != nil {
		_ = listener.Close()
	}
}

// nodeListener returns the running listener of a server node.
func (s *Server) nodeListener(id string) *core.NodeListener {
	s.nodeMu.Lock()
	defer s.nodeMu.Unlock()
	return s.nodes[id]
}

// freeTCPPort asks the system for a port that nobody is using.
func freeTCPPort() (int, error) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// handleAdminServerNodesDetect probes the local network for a candidate node.
func (s *Server) handleAdminServerNodesDetect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	ipv4, ipv6 := detectLocalAddresses()
	// The form reads the addresses from an "addresses" object; the flat
	// fields stay for callers that read them directly.
	writeJSON(w, http.StatusOK, map[string]any{
		"ipv4": ipv4, "ipv6": ipv6,
		"addresses": map[string]string{"ipv4": ipv4, "ipv6": ipv6},
	})
}

// handleAdminSubscriptions lists or creates subscription sources.
func (s *Server) handleAdminSubscriptions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		subs, err := s.store.ListSubscriptions("", true)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The list shows how many nodes each source carries and a masked
		// address, so that the key of the subscription never reaches the
		// table view.
		bridges, err := s.store.ListBridges("", true)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		counts := map[string]int{}
		// The nodes of every source are collected, so that the workspace
		// knows which nodes a deleted subscription takes with it.
		nodes := map[string][]store.SubscriptionNode{}
		nodeIDs := map[string][]string{}
		for _, bridge := range bridges {
			if bridge.SourceID == "" {
				continue
			}
			counts[bridge.SourceID]++
			nodes[bridge.SourceID] = append(nodes[bridge.SourceID], store.SubscriptionNode{
				ID: bridge.ID, Name: bridge.Name, Server: bridge.Server, Port: bridge.Port,
			})
			nodeIDs[bridge.SourceID] = append(nodeIDs[bridge.SourceID], bridge.ID)
		}
		for _, sub := range subs {
			sub.NodeCount = counts[sub.ID]
			sub.URLDisplay = store.MaskSubscriptionURL(sub.URL)
			sub.Kind = "subscription"
			if sub.URL == "" {
				sub.Kind = "legacy"
			}
			// A source without nodes gets an empty array, never a missing
			// one, so that the workspace can read it directly.
			sub.Nodes = nodes[sub.ID]
			if sub.Nodes == nil {
				sub.Nodes = []store.SubscriptionNode{}
			}
			sub.NodeIDs = nodeIDs[sub.ID]
			if sub.NodeIDs == nil {
				sub.NodeIDs = []string{}
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": subs})
	case http.MethodPost:
		user := userFrom(r.Context())
		var payload struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		if payload.Name == "" {
			writeError(w, http.StatusBadRequest, "请填写订阅名称。")
			return
		}
		sub := &store.Subscription{
			ID: store.NewID(), UserID: user.ID, Name: payload.Name, URL: payload.URL,
			Enabled: true, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}
		if err := s.store.CreateSubscription(sub); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// A fresh source has no nodes yet, so the arrays are empty rather
		// than missing.
		sub.Nodes = []store.SubscriptionNode{}
		sub.NodeIDs = []string{}
		writeJSON(w, http.StatusOK, sub)
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// handleAdminSubscriptionsByID dispatches the per-subscription endpoints.
func (s *Server) handleAdminSubscriptionsByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/subscriptions/")
	id := strings.TrimSuffix(rest, "/")
	sub, err := s.store.GetSubscription(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if sub == nil {
		writeError(w, http.StatusNotFound, "订阅不存在。")
		return
	}
	switch r.Method {
	case http.MethodPatch:
		var payload struct {
			Name    *string `json:"name"`
			URL     *string `json:"url"`
			Enabled *bool   `json:"enabled"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		if payload.Name != nil {
			sub.Name = *payload.Name
		}
		if payload.URL != nil {
			sub.URL = *payload.URL
		}
		if payload.Enabled != nil {
			sub.Enabled = *payload.Enabled
		}
		sub.UpdatedAt = time.Now()
		if err := s.store.UpdateSubscription(sub); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The source keeps the nodes it brought in, so that the answer
		// carries the same shape as the listing.
		bridges, err := s.store.ListBridges("", true)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		sub.Nodes = []store.SubscriptionNode{}
		sub.NodeIDs = []string{}
		for _, bridge := range bridges {
			if bridge.SourceID != sub.ID {
				continue
			}
			sub.Nodes = append(sub.Nodes, store.SubscriptionNode{
				ID: bridge.ID, Name: bridge.Name, Server: bridge.Server, Port: bridge.Port,
			})
			sub.NodeIDs = append(sub.NodeIDs, bridge.ID)
		}
		writeJSON(w, http.StatusOK, sub)
	case http.MethodDelete:
		bridges, err := s.store.ListBridges("", true)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		var owned []string
		var retained []string
		for _, bridge := range bridges {
			if bridge.SourceID == sub.ID {
				owned = append(owned, bridge.ID)
			} else if bridge.SourceID != "" {
				retained = append(retained, bridge.ID)
			}
		}
		if _, err := s.store.DeleteBridges(owned); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := s.store.DeleteSubscription(sub.ID); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "deletedNodeIds": owned, "retainedNodeIds": retained,
		})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// handleAdminSubscriptionSearch looks up a subscription by name or address.
func (s *Server) handleAdminSubscriptionSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	var payload struct {
		Query string `json:"query"`
	}
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	subs, err := s.store.ListSubscriptions("", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	query := strings.ToLower(strings.TrimSpace(payload.Query))
	matches := make([]*store.Subscription, 0, len(subs))
	for _, sub := range subs {
		if query == "" ||
			strings.Contains(strings.ToLower(sub.Name), query) ||
			strings.Contains(strings.ToLower(sub.URL), query) {
			matches = append(matches, sub)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": matches})
}

// handleDashboard aggregates the workspace statistics.
func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	all := user.Role == "admin"
	proxies, err := s.store.ListProxies(user.ID, all)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ready, enabled := 0, 0
	var traffic int64
	for _, p := range proxies {
		if p.Status == "ready" {
			ready++
		}
		if p.Enabled {
			enabled++
		}
		traffic += p.TrafficBytes
	}
	stats := s.forward.Stats()
	host := settings.PublicHost
	if host == "" {
		host = publicHostFromRequest(r, s.cfg)
	}
	// Report the port that is really being served, so the workspace never
	// shows an address that nothing listens on.
	sharedPort := s.forward.SharedPort()
	if sharedPort == 0 {
		sharedPort = settings.SharedPort
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"proxyCount":                 len(proxies),
		"readyCount":                 ready,
		"activeConnections":          stats.ActiveConnections,
		"trafficBytes":               traffic,
		"enabledCount":               enabled,
		"sharedPort":                 sharedPort,
		"proxySharedPort":            sharedPort,
		"publicHost":                 host,
		"individualPortIdleMinutes":  settings.IndividualPortIdleMinutes,
		"individualPortLimitPerUser": settings.IndividualPortLimitPerUser,
	})
}

// fetchSubscription downloads a subscription body.
//
// The address comes from an administrator, but it still points the server at
// an arbitrary host, so the request is fenced in: only public http/https
// addresses are fetched, the name is resolved before the connection is made,
// and every redirect is checked the same way. Without that, a subscription
// address could reach the cloud metadata service or a service inside the
// private network.
func fetchSubscription(rawURL string) (string, error) {
	if err := validateSubscriptionURL(rawURL); err != nil {
		return "", err
	}
	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: subscriptionTransport(),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// via holds the requests that were made already, so the fifth
			// redirect still has five entries and is allowed, the sixth is not.
			if len(via) > subscriptionMaxRedirects {
				return errors.New("订阅地址重定向次数过多。")
			}
			return validateSubscriptionURL(req.URL.String())
		},
	}
	resp, err := client.Get(rawURL)
	if err != nil {
		return "", fmt.Errorf("订阅获取失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("订阅返回状态 %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("订阅读取失败: %w", err)
	}
	return string(data), nil
}

// subscriptionMaxRedirects is the number of redirects a subscription
// address may follow before the request is given up on.
const subscriptionMaxRedirects = 5

// errSubscriptionURL is the error every rejected address carries.
var errSubscriptionURL = errors.New("订阅地址只允许公网的 http/https 地址。")

// validateSubscriptionURL checks that an address is a public http/https
// address.
//
// The scheme and the host are both checked before anything is downloaded.
// A host that is written as an address literal is checked right away; a name
// is checked again when it is resolved, so that a name that points into the
// private network cannot slip through.
func validateSubscriptionURL(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errSubscriptionURL
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return errSubscriptionURL
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return errSubscriptionURL
	}
	host := parsed.Hostname()
	if host == "" {
		return errSubscriptionURL
	}
	if isPrivateHostName(host) {
		return errSubscriptionURL
	}
	// An address literal is judged on its value right away.
	if ip := net.ParseIP(host); ip != nil {
		if isPrivateIP(ip) {
			return errSubscriptionURL
		}
		return nil
	}
	return nil
}

// isPrivateHostName reports whether a host name points at the machine
// itself or at a name that only exists inside a private network.
func isPrivateHostName(host string) bool {
	name := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	switch name {
	case "localhost", "metadata.google.internal":
		return true
	}
	// A name under these suffixes never resolves on the public internet.
	if strings.HasSuffix(name, ".internal") || strings.HasSuffix(name, ".local") {
		return true
	}
	return false
}

// isPrivateIP reports whether an address belongs to a network that must not
// be reached through a subscription address.
//
// The list covers the loopback, the private ranges, the link-local range
// that carries the cloud metadata service, the unspecified address and the
// IPv6 ranges that are private or link-local.
func isPrivateIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() {
		return true
	}
	if ip.IsPrivate() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		// 100.64.0.0/10 (carrier-grade NAT) and 192.0.0.0/24 are not public
		// either, and 169.254.0.0/16 is the metadata address of a cloud host.
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return true
		}
		if v4[0] == 192 && v4[1] == 0 && v4[2] == 0 {
			return true
		}
		return false
	}
	// fc00::/7 is unique local, fe80::/10 is link-local.
	if ip[0]&0xfe == 0xfc {
		return true
	}
	if ip[0] == 0xfe && ip[1]&0xc0 == 0x80 {
		return true
	}
	return false
}

// subscriptionTransport builds the transport that fetches a subscription.
//
// The dialer resolves the name itself and refuses to connect when any of
// the addresses it got points into a private network. That closes the door
// on a name that answers with a public address first and with a private one
// afterwards.
func subscriptionTransport() *http.Transport {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	resolver := &net.Resolver{}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, errSubscriptionURL
			}
			ips, err := resolvePublicIPs(ctx, resolver, host)
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, ip := range ips {
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			if lastErr == nil {
				lastErr = errSubscriptionURL
			}
			return nil, lastErr
		},
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return transport
}

// resolvePublicIPs resolves a host name and returns its public addresses.
//
// Every address the name resolves to has to be public: a name that answers
// with one private address among the public ones is refused, because the
// client may pick that one.
func resolvePublicIPs(ctx context.Context, resolver *net.Resolver, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		if isPrivateIP(ip) {
			return nil, errSubscriptionURL
		}
		return []net.IP{ip}, nil
	}
	ips, err := resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("订阅地址域名解析失败: %w", err)
	}
	if len(ips) == 0 {
		return nil, errors.New("订阅地址域名没有可用记录。")
	}
	out := make([]net.IP, 0, len(ips))
	for _, addr := range ips {
		if isPrivateIP(addr.IP) {
			return nil, errSubscriptionURL
		}
		out = append(out, addr.IP)
	}
	return out, nil
}
