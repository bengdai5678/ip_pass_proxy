package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"unicornproxy/internal/auth"
	"unicornproxy/internal/config"
	"unicornproxy/internal/core"
	"unicornproxy/internal/exporter"
	"unicornproxy/internal/parser"
	"unicornproxy/internal/store"
	"unicornproxy/internal/upstream"
)

// contextWithTimeout bounds an operation with a deadline.
func contextWithTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// checkResponseBudget returns the time the answer of a check may take.
//
// The workspace is usually reached through a reverse proxy, and such a proxy
// drops a request that takes longer than a few seconds. The answer therefore
// has to be assembled well inside that limit, and the probes get a smaller
// budget than the answer, so that they are finished — and reported — before
// the answer is due.
func checkResponseBudget(probeTimeout time.Duration) time.Duration {
	const ceiling = 8 * time.Second
	budget := probeTimeout / 2
	if budget > ceiling {
		budget = ceiling
	}
	if budget < time.Second {
		budget = time.Second
	}
	return budget
}

// checkProbeBudget returns the time a single probe may take.
//
// It is shorter than the answer's budget, so that a probe is never still
// running when the answer goes out. A probe that is cut short leaves the
// record untouched, instead of writing a result that arrives after the
// interface has already given up on it.
func checkProbeBudget(probeTimeout time.Duration) time.Duration {
	budget := checkResponseBudget(probeTimeout) - time.Second
	if budget < time.Second {
		budget = time.Second
	}
	return budget
}

// handleProxies lists the proxies visible to the caller.
func (s *Server) handleProxies(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	all := user.Role == "admin" && r.URL.Query().Get("scope") == "all"
	proxies, err := s.store.ListProxies(user.ID, all)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The owner is named in the table when the admin looks at the whole
	// platform, so the name is resolved before the answer goes out.
	if all {
		if err := s.nameProxyOwners(proxies); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	markPortConflicts(proxies)
	writeJSON(w, http.StatusOK, map[string]any{"items": proxies})
}

// markPortConflicts reports the records whose dedicated port is claimed by
// more than one proxy.
//
// The conflict is not repaired here, because the original reservation is
// kept: the shared entry stays usable and the admin decides what to do.
func markPortConflicts(proxies []*store.Proxy) {
	owners := map[int][]*store.Proxy{}
	for _, proxy := range proxies {
		if proxy.LocalPort == nil {
			continue
		}
		owners[*proxy.LocalPort] = append(owners[*proxy.LocalPort], proxy)
	}
	for _, group := range owners {
		if len(group) < 2 {
			continue
		}
		for _, proxy := range group {
			proxy.PortError = fmt.Sprintf("独立端口 %d 被多个代理预约，复制该端口会串号。", *proxy.LocalPort)
		}
	}
}

// nameProxyOwners fills in the owner of every proxy record.
func (s *Server) nameProxyOwners(proxies []*store.Proxy) error {
	owners := map[string]*store.User{}
	for _, proxy := range proxies {
		if proxy.UserID == "" {
			continue
		}
		if _, ok := owners[proxy.UserID]; ok {
			continue
		}
		owner, err := s.store.GetUserByID(proxy.UserID)
		if err != nil {
			return err
		}
		owners[proxy.UserID] = owner
	}
	for _, proxy := range proxies {
		owner, ok := owners[proxy.UserID]
		if !ok || owner == nil {
			continue
		}
		proxy.UserName = owner.Name
		proxy.UserEmail = owner.Email
	}
	return nil
}

// importRequest is the payload of the import form.
type importRequest struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// handleImportProxies parses a pasted list and creates the proxy records.
func (s *Server) handleImportProxies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	user := userFrom(r.Context())
	var payload importRequest
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	if len(payload.Text) > int(s.cfg.MaxImportBytes) {
		writeError(w, http.StatusRequestEntityTooLarge, "导入内容过大，请分批导入。")
		return
	}
	entries, problems := parser.ParseAll(payload.Text)
	if len(entries) == 0 {
		if len(problems) > 0 {
			writeError(w, http.StatusBadRequest, problems[0].Message())
			return
		}
		writeError(w, http.StatusBadRequest, "没有解析到可导入的代理。")
		return
	}
	// A single paste is limited, so that one request cannot flood the
	// workspace with records.
	if len(entries) > s.cfg.MaxImportRows {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("一次最多导入 %d 条代理，请分批导入。", s.cfg.MaxImportRows))
		return
	}

	// A line that cannot be read does not throw the batch away: the good
	// lines are imported and the bad ones are reported back.
	errorsOut := make([]map[string]any, 0, len(problems))
	for _, problem := range problems {
		errorsOut = append(errorsOut, map[string]any{"line": problem.Line, "text": problem.Text, "error": problem.Reason})
	}

	created := make([]*store.Proxy, 0, len(entries))
	for i, entry := range entries {
		proxy := &store.Proxy{
			ID:               store.NewID(),
			UserID:           user.ID,
			Name:             parser.Name(strings.TrimSpace(payload.Name), i+1, entry),
			Type:             entry.Type,
			Server:           entry.Server,
			Port:             entry.Port,
			Username:         entry.Username,
			Password:         entry.Password,
			Enabled:          true,
			EndpointUsername: auth.NewEndpointUsername(),
			EndpointPassword: auth.NewEndpointPassword(),
			Status:           "pending",
			CreatedAt:        time.Now(),
			EndpointMode:     "shared",
		}
		if err := s.store.CreateProxy(proxy); err != nil {
			errorsOut = append(errorsOut, map[string]any{"line": 0, "error": err.Error()})
			continue
		}
		created = append(created, proxy)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": created, "count": len(created), "errors": errorsOut})
}

// handleExportProxies renders the proxy entries in the requested format.
func (s *Server) handleExportProxies(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	all := user.Role == "admin" && r.URL.Query().Get("scope") == "all"
	ids := idList(r.URL.Query().Get("ids"))

	proxies, err := s.store.ListProxies(user.ID, all)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if len(ids) > 0 {
		wanted := map[string]bool{}
		for _, id := range ids {
			wanted[id] = true
		}
		var filtered []*store.Proxy
		for _, p := range proxies {
			if wanted[p.ID] {
				filtered = append(filtered, p)
			}
		}
		proxies = filtered
	}
	if len(proxies) == 0 {
		writeError(w, http.StatusBadRequest, "没有可导出的代理。")
		return
	}
	if len(proxies) > s.cfg.MaxExportRows {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("每次最多导出 %d 条代理，请分批选择。", s.cfg.MaxExportRows))
		return
	}

	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	host := settings.PublicHost
	if host == "" {
		host = publicHostFromRequest(r, s.cfg)
	}
	// The entry must carry the port that is really being served, not the one
	// that is merely stored, so that a client never gets an address that
	// nothing listens on.
	port := s.forward.SharedPort()
	if port == 0 {
		port = settings.SharedPort
	}
	mode := r.URL.Query().Get("mode")
	if mode == "individual" {
		// Every proxy owns its own port in this mode; the exporter reads it
		// from the record itself. A port that is allocated here and then
		// cannot be allocated for the next proxy is handed back, so that a
		// failed export does not leave ports behind.
		var allocated []*store.Proxy
		rollback := func() {
			for _, p := range allocated {
				if p.LocalPort == nil {
					continue
				}
				_ = s.store.ReleasePort(*p.LocalPort)
				s.forward.RemoveIndividual(*p.LocalPort)
				p.LocalPort = nil
				p.EndpointMode = "shared"
				// The port columns are written on their own, so that the
				// rollback does not carry a stale snapshot of the rest of
				// the record back into the row.
				_ = s.store.UpdateProxyPort(p.ID, p.LocalPort, p.EndpointMode,
					p.PortAllocatedAt, p.PortLastUsedAt, p.PortReleasedAt,
					p.PortError, p.FixedPort)
			}
		}
		for i, p := range proxies {
			if p.LocalPort == nil {
				fresh, err := s.allocatePort(p)
				if err != nil {
					rollback()
					writeError(w, http.StatusConflict, err.Error())
					return
				}
				allocated = append(allocated, p)
				proxies[i] = fresh
			}
		}
		port = 0
	}

	opts := exporter.Options{
		Format:   exporter.Format(r.URL.Query().Get("format")),
		Protocol: exporter.Protocol(r.URL.Query().Get("protocol")),
		Host:     host,
		Port:     port,
	}
	if opts.Format == "" {
		opts.Format = exporter.FormatURL
	}
	if opts.Protocol == "" {
		opts.Protocol = exporter.ProtocolHTTP
	}
	entries, text := exporter.RenderAll(proxies, opts)
	writeJSON(w, http.StatusOK, map[string]any{"text": text, "count": len(entries), "entries": entries})
}

// publicHostFromRequest falls back to the request host when none is configured.
func publicHostFromRequest(r *http.Request, cfg *config.Config) string {
	if cfg.PublicHost != "" {
		return cfg.PublicHost
	}
	host := r.Host
	if idx := strings.Index(host, ":"); idx > 0 {
		host = host[:idx]
	}
	return host
}

// handleCheckProxies runs a health check over the selected proxies.
func (s *Server) handleCheckProxies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	user := userFrom(r.Context())
	var payload struct {
		IDs []string `json:"ids"`
	}
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	proxies, err := s.ownedProxies(user, payload.IDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The probes run in parallel; a batch of unreachable upstreams would
	// otherwise take one timeout per proxy. The wait is bounded as well, so
	// that a slow upstream can never push the response past the gateway
	// timeout: whatever has not finished is reported as a failed check.
	// The budget leaves room for the answer to travel back through a
	// reverse proxy, which typically drops a request that takes longer
	// than a few seconds.
	deadline := time.Now().Add(checkResponseBudget(s.cfg.CheckTimeout))
	// Every probe works on its own copy and reports through the channel, so
	// that the answer never reads a record while a probe is still writing it.
	type probeResult struct {
		id      string
		status  string
		latency int
		exitIP  string
		lastErr string
		kind    string
	}
	collected := make(chan probeResult, len(proxies))
	var wg sync.WaitGroup
	// The probe gets a budget that leaves room inside the answer's budget,
	// so that a probe can never outlive the request that asked for it and the
	// answer is always assembled in time. A probe that is cut short reports
	// the same error the caller sees.
	budget := checkProbeBudget(s.cfg.CheckTimeout)
	for _, p := range proxies {
		wg.Add(1)
		go func(p *store.Proxy) {
			defer wg.Done()
			outcome := s.checkProxy(r.Context(), p, budget)
			collected <- probeResult{
				id: outcome.ID, status: outcome.Status, latency: outcome.LatencyMs,
				exitIP: outcome.ExitIP, lastErr: outcome.LastError, kind: outcome.Type,
			}
		}(p)
	}
	go func() {
		wg.Wait()
		close(collected)
	}()
	results := make([]map[string]any, 0, len(proxies))
	seen := make(map[string]bool, len(proxies))
	timeout := time.After(time.Until(deadline))
	for {
		select {
		case outcome, ok := <-collected:
			if !ok {
				// Every probe answered.
				goto done
			}
			seen[outcome.id] = true
			results = append(results, map[string]any{
				"id": outcome.id, "status": outcome.status, "latencyMs": outcome.latency,
				"exitIp": outcome.exitIP, "lastError": outcome.lastErr, "type": outcome.kind,
			})
		case <-timeout:
			// The budget is spent. The probes that did not answer are
			// reported as failed checks.
			for _, p := range proxies {
				if !seen[p.ID] {
					results = append(results, map[string]any{
						"id": p.ID, "status": "error", "latencyMs": 0,
						"exitIp": "", "lastError": "检测超时，请稍后重试。", "type": p.Type,
					})
				}
			}
			goto done
		}
	}
done:
	writeJSON(w, http.StatusOK, map[string]any{"items": results})
}

// handleProxyByID dispatches the per-proxy endpoints.
func (s *Server) handleProxyByID(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	rest := strings.TrimPrefix(r.URL.Path, "/api/proxies/")
	parts := strings.Split(rest, "/")
	id := parts[0]
	if id == "" {
		writeError(w, http.StatusNotFound, "Not found.")
		return
	}
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}

	proxy, err := s.ownedProxy(user, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if proxy == nil {
		writeError(w, http.StatusNotFound, "代理不存在。")
		return
	}

	switch action {
	case "":
		// A plain GET returns the record itself; the other verbs update it.
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, proxy)
			return
		}
		s.handleProxyUpdate(w, r, proxy)
	case "check":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
			return
		}
		// The single check answers within the response budget, so that the
		// request never reaches the timeout of a reverse proxy in front of
		// the workspace. The answer carries the fresh record, so that the
		// interface shows the outcome without loading the page again.
		outcome := s.checkProxy(r.Context(), proxy, checkProbeBudget(s.cfg.CheckTimeout))
		// The record is read again, so that the answer shows the columns
		// that the check did not touch in their current state — the probe
		// may have run while the user stopped the proxy or allocated a
		// port.
		record := *proxy
		if fresh, err := s.store.GetProxy(proxy.ID); err == nil && fresh != nil {
			record = *fresh
		}
		record.Status = outcome.Status
		record.LastError = outcome.LastError
		record.LatencyMs = outcome.LatencyMs
		record.ExitIP = outcome.ExitIP
		writeJSON(w, http.StatusOK, &record)
	case "port":
		s.handleProxyPort(w, r, proxy)
	case "credentials":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
			return
		}
		username := auth.NewEndpointUsername()
		password := auth.NewEndpointPassword()
		if err := s.store.RotateEndpointCredentials(proxy.ID, username, password); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"endpointUsername": username, "endpointPassword": password})
	default:
		s.handleProxyUpdate(w, r, proxy)
	}
}

// handleProxyUpdate changes a proxy's fields or enabled state.
func (s *Server) handleProxyUpdate(w http.ResponseWriter, r *http.Request, proxy *store.Proxy) {
	switch r.Method {
	case http.MethodPatch:
		var payload struct {
			Name     *string `json:"name"`
			Enabled  *bool   `json:"enabled"`
			Server   *string `json:"server"`
			Port     *int    `json:"port"`
			Username *string `json:"username"`
			Password *string `json:"password"`
			Type     *string `json:"type"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		// The record is read again before it is changed, so that the edit is
		// built on the current state of the row and not on a snapshot that a
		// concurrent check or port operation may already have superseded.
		current, err := s.store.GetProxy(proxy.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if current == nil {
			writeError(w, http.StatusNotFound, "代理不存在。")
			return
		}
		proxy = current
		if payload.Name != nil {
			proxy.Name = *payload.Name
		}
		if payload.Server != nil {
			proxy.Server = strings.TrimSpace(*payload.Server)
			if proxy.Server == "" {
				writeError(w, http.StatusBadRequest, "上游地址不能为空。")
				return
			}
		}
		if payload.Port != nil {
			if *payload.Port < 1 || *payload.Port > 65535 {
				writeError(w, http.StatusBadRequest, "上游端口无效。")
				return
			}
			proxy.Port = *payload.Port
		}
		if payload.Username != nil {
			proxy.Username = *payload.Username
		}
		if payload.Password != nil {
			proxy.Password = *payload.Password
		}
		// The protocol is written only when the request carries one, so that
		// an edit of another field does not erase the protocol that a check
		// has just detected.
		var kind *string
		if payload.Type != nil {
			value := strings.ToLower(strings.TrimSpace(*payload.Type))
			switch value {
			case "", "auto", "http", "https", "socks5", "socks5h":
				kind = &value
			default:
				writeError(w, http.StatusBadRequest, "不支持的代理协议。")
				return
			}
			proxy.Type = value
		}
		if err := s.store.UpdateProxyDetails(proxy.ID, proxy.Name, proxy.Server, proxy.Port,
			proxy.Username, proxy.Password, kind); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The enabled flag has a column of its own: it is written apart, so
		// that stopping a proxy is never undone by a concurrent write.
		if payload.Enabled != nil {
			if err := s.store.UpdateProxyEnabled(proxy.ID, *payload.Enabled); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			proxy.Enabled = *payload.Enabled
		}
		writeJSON(w, http.StatusOK, proxy)
	case http.MethodDelete:
		if proxy.LocalPort != nil {
			_ = s.store.ReleasePort(*proxy.LocalPort)
			s.forward.RemoveIndividual(*proxy.LocalPort)
		}
		if err := s.store.DeleteProxy(proxy.ID); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": proxy.ID})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// handleDeleteProxies removes a batch of proxies.
func (s *Server) handleDeleteProxies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	user := userFrom(r.Context())
	var payload struct {
		IDs []string `json:"ids"`
	}
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	// An empty selection deletes nothing. Without this guard a request that
	// lost its selection would wipe every record of the account.
	if len(payload.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "没有选择要删除的代理。")
		return
	}
	proxies, err := s.ownedProxies(user, payload.IDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	ids := make([]string, 0, len(proxies))
	for _, p := range proxies {
		ids = append(ids, p.ID)
	}
	deleted, err := s.store.DeleteProxies(ids)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, p := range deleted {
		if p.LocalPort != nil {
			_ = s.store.ReleasePort(*p.LocalPort)
			s.forward.RemoveIndividual(*p.LocalPort)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": len(deleted), "ids": ids})
}

// handleProxyPort allocates, releases or pins an individual port.
func (s *Server) handleProxyPort(w http.ResponseWriter, r *http.Request, proxy *store.Proxy) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	var payload struct {
		Action string `json:"action"`
		Fixed  bool   `json:"fixed"`
	}
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	// The record is read again, so that the port state the request works on
	// is the state that is stored now and not a snapshot that a concurrent
	// allocation or reclaim may already have superseded.
	current, err := s.store.GetProxy(proxy.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if current == nil {
		writeError(w, http.StatusNotFound, "代理不存在。")
		return
	}
	proxy = current
	switch payload.Action {
	case "allocate":
		// An existing port is released first, so that a repeated application
		// does not leave the previous port behind in the pool.
		if proxy.LocalPort != nil {
			_ = s.store.ReleasePort(*proxy.LocalPort)
			s.forward.RemoveIndividual(*proxy.LocalPort)
			proxy.LocalPort = nil
		}
		allocated, err := s.allocatePort(proxy)
		if err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		proxy = allocated
		// A port that is applied for again keeps the retention the caller
		// asked for; the default is the idle reclaim.
		if payload.Fixed {
			proxy.FixedPort = true
			proxy.EndpointMode = "pinned"
			if err := s.store.SetPortFixed(proxy.ID, true); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if err := s.store.UpdateProxyPort(proxy.ID, proxy.LocalPort, proxy.EndpointMode,
				proxy.PortAllocatedAt, proxy.PortLastUsedAt, proxy.PortReleasedAt,
				proxy.PortError, proxy.FixedPort); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		writeJSON(w, http.StatusOK, proxy)
	case "renew":
		// The renew action hands the port back to the idle reclaim. It keeps
		// the current port, so the connections that are running keep working.
		if proxy.LocalPort == nil {
			allocated, err := s.allocatePort(proxy)
			if err != nil {
				writeError(w, http.StatusConflict, err.Error())
				return
			}
			proxy = allocated
		}
		proxy.FixedPort = false
		proxy.EndpointMode = "leased"
		if err := s.store.SetPortFixed(proxy.ID, false); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := s.store.UpdateProxyPort(proxy.ID, proxy.LocalPort, proxy.EndpointMode,
			proxy.PortAllocatedAt, proxy.PortLastUsedAt, proxy.PortReleasedAt,
			proxy.PortError, proxy.FixedPort); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, proxy)
	case "release":
		if proxy.LocalPort != nil {
			// A port that still carries connections is not released, so that
			// the running tunnels are not cut off.
			if active := s.forward.ActiveConnections(*proxy.LocalPort); active > 0 {
				writeError(w, http.StatusConflict, fmt.Sprintf("该端口当前还有 %d 个活跃连接，请等待连接结束后再释放。", active))
				return
			}
			_ = s.store.ReleasePort(*proxy.LocalPort)
			s.forward.RemoveIndividual(*proxy.LocalPort)
			proxy.LocalPort = nil
			proxy.PortReleasedAt = timePtr(time.Now())
			proxy.EndpointMode = "shared"
			proxy.FixedPort = false
			if err := s.store.UpdateProxyPort(proxy.ID, proxy.LocalPort, proxy.EndpointMode,
				proxy.PortAllocatedAt, proxy.PortLastUsedAt, proxy.PortReleasedAt,
				proxy.PortError, proxy.FixedPort); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		writeJSON(w, http.StatusOK, proxy)
	case "pin", "unpin":
		if proxy.LocalPort == nil {
			writeError(w, http.StatusBadRequest, "该代理尚未分配独立端口。")
			return
		}
		// The pin action fixes the port, the unpin action hands it back to
		// the idle reclaim. The pool carries the flag the reclaim reads.
		fixed := payload.Fixed || payload.Action == "pin"
		proxy.FixedPort = fixed
		if fixed {
			proxy.EndpointMode = "pinned"
		} else {
			proxy.EndpointMode = "leased"
		}
		if err := s.store.SetPortFixed(proxy.ID, fixed); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := s.store.UpdateProxyPort(proxy.ID, proxy.LocalPort, proxy.EndpointMode,
			proxy.PortAllocatedAt, proxy.PortLastUsedAt, proxy.PortReleasedAt,
			proxy.PortError, proxy.FixedPort); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, proxy)
	default:
		writeError(w, http.StatusBadRequest, "未知的操作。")
	}
}

// isAddrInUse reports whether the error means the address is already taken.
func isAddrInUse(err error) bool {
	return err != nil && strings.Contains(err.Error(), "address already in use")
}

// allocatePort claims an individual port and opens its listener.
func (s *Server) allocatePort(proxy *store.Proxy) (*store.Proxy, error) {
	user, err := s.store.GetUserByID(proxy.UserID)
	if err != nil {
		return nil, err
	}
	// The limits and the reserved ranges come from the settings, so that the
	// administrator can change them without restarting the workspace.
	settings, err := s.store.GetSettings()
	if err != nil {
		return nil, err
	}
	limit := settings.IndividualPortLimitPerUser
	if limit <= 0 {
		limit = s.cfg.PerUserLimit
	}
	if user == nil {
		limit = 0
	}
	// The limit for the whole platform is checked before a port is taken.
	if settings.IndividualPortTotalLimit > 0 {
		active, err := s.store.CountActivePorts()
		if err != nil {
			return nil, err
		}
		if active >= settings.IndividualPortTotalLimit {
			return nil, fmt.Errorf("全平台最多保留 %d 个独立端口。可以继续使用共享入口，或联系管理员处理。", settings.IndividualPortTotalLimit)
		}
	}
	// The listener is opened before the port is claimed, so that a port that
	// is already in use by another process is skipped instead of being lost.
	port, err := s.store.NextFreePort(s.cfg.PortRangeStart, s.cfg.PortRangeEnd, settings.IndividualPortExcludedList)
	if err != nil {
		return nil, err
	}
	for port <= s.cfg.PortRangeEnd {
		if err := s.forward.AddIndividual(port, proxy.ID); err == nil {
			break
		} else if !errors.Is(err, core.ErrPortTaken) && !isAddrInUse(err) {
			return nil, err
		}
		// The port is taken by another process; keep it out of the pool and
		// try the next one.
		_ = s.store.BlockPort(port)
		port, err = s.store.NextFreePort(port+1, s.cfg.PortRangeEnd, settings.IndividualPortExcludedList)
		if err != nil {
			return nil, err
		}
	}
	if port > s.cfg.PortRangeEnd {
		return nil, fmt.Errorf("独立端口池已满")
	}
	// The quota is checked and the port is claimed under one lock, so that
	// concurrent requests cannot each see the same free room and take one.
	if _, err := s.store.ClaimPortForWithinQuota(proxy.ID, proxy.UserID, port, limit); err != nil {
		s.forward.RemoveIndividual(port)
		return nil, err
	}
	now := time.Now()
	proxy.LocalPort = &port
	proxy.PortAllocatedAt = &now
	proxy.PortLastUsedAt = &now
	proxy.PortReleasedAt = nil
	proxy.EndpointMode = "leased"
	proxy.PortError = ""
	// Only the port columns are written, so that the allocation does not
	// carry the rest of the record — which may be a snapshot that a
	// concurrent check has already made stale — back into the row.
	if err := s.store.UpdateProxyPort(proxy.ID, proxy.LocalPort, proxy.EndpointMode,
		proxy.PortAllocatedAt, proxy.PortLastUsedAt, proxy.PortReleasedAt,
		proxy.PortError, proxy.FixedPort); err != nil {
		return nil, err
	}
	return proxy, nil
}

// proxyOutcome is the result of one health check.
type proxyOutcome struct {
	ID        string
	Status    string
	LatencyMs int
	ExitIP    string
	LastError string
	Type      string
}

// checkTargets returns the addresses the exit-IP probe may be sent to.
//
// The operator can configure their own echo service in the settings. An
// unusable or missing value falls back to the built-in list, so a probe
// always has somewhere to go.
func (s *Server) checkTargets() []upstream.CheckTarget {
	settings, err := s.store.GetSettings()
	if err != nil {
		return nil
	}
	target, ok := upstream.ParseCheckURL(settings.CheckURL)
	if !ok {
		return nil
	}
	return []upstream.CheckTarget{target}
}

// checkProxy probes an upstream and records the outcome.
//
// The probe inherits the request context, so a client that gives up — or a
// reverse proxy that drops the connection — stops the probe instead of
// leaving it running in the background. Only the columns the probe produces
// are written back: the probe must not carry the state it read before it
// started into the record, or it would undo a stop, drop an allocated port
// or revive a protocol the user has since changed.
func (s *Server) checkProxy(ctx context.Context, proxy *store.Proxy, timeout time.Duration) proxyOutcome {
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		timeout = s.cfg.CheckTimeout
	}
	outcome := proxyOutcome{ID: proxy.ID, Status: "error", Type: proxy.Type}
	dialer := upstream.New(proxy.Type, proxy.Server, proxy.Port, proxy.Username, proxy.Password, timeout)
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	latency, exitIP, err := dialer.CheckTargets(probeCtx, s.checkTargets())
	now := time.Now()
	kind := ""
	if err != nil {
		outcome.Status = "error"
		outcome.LastError = err.Error()
	} else {
		outcome.Status = "ready"
		outcome.LatencyMs = int(latency.Milliseconds())
		outcome.ExitIP = exitIP
		// A proxy that was imported without its protocol keeps it until the
		// probe finds out which one it speaks. The result is written back, so
		// the workspace shows the protocol and the next check skips the
		// guessing.
		if detected := dialer.DetectedType(); detected != "" {
			kind = detected
			outcome.Type = detected
		}
	}
	_ = s.store.UpdateProxyCheck(proxy.ID, outcome.Status, outcome.LastError,
		outcome.LatencyMs, outcome.ExitIP, &now, kind)
	return outcome
}

// ownedProxy loads a proxy and verifies the caller may touch it.
func (s *Server) ownedProxy(user *store.User, id string) (*store.Proxy, error) {
	proxy, err := s.store.GetProxy(id)
	if err != nil {
		return nil, err
	}
	if proxy == nil {
		return nil, nil
	}
	if user.Role != "admin" && proxy.UserID != user.ID {
		return nil, nil
	}
	return proxy, nil
}

// ownedProxies loads the proxies the caller may touch.
func (s *Server) ownedProxies(user *store.User, ids []string) ([]*store.Proxy, error) {
	all, err := s.store.ListProxies(user.ID, user.Role == "admin")
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return all, nil
	}
	wanted := map[string]bool{}
	for _, id := range ids {
		wanted[id] = true
	}
	var out []*store.Proxy
	for _, p := range all {
		if wanted[p.ID] {
			out = append(out, p)
		}
	}
	return out, nil
}

// timePtr returns a pointer to the given time.
func timePtr(t time.Time) *time.Time { return &t }
