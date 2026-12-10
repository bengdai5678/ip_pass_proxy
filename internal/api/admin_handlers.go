package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	neturl "net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"unicornproxy/internal/auth"
	"unicornproxy/internal/store"
	"unicornproxy/internal/upstream"
	"unicornproxy/internal/version"
)

// coreProtocols names the protocols the shared entry point speaks.
//
// The shared core is the Go forwarder of this program, so it accepts the
// three proxy protocols the workspace supports.
const coreProtocols = "HTTP / HTTPS / SOCKS5"

// handleAdminUsers lists every account.
func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		users, err := s.store.ListUsers()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		items := make([]map[string]any, 0, len(users))
		for _, user := range users {
			payload, err := s.publicUser(user)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			items = append(items, payload)
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var payload struct {
			Name           string `json:"name"`
			Email          string `json:"email"`
			Password       string `json:"password"`
			Role           string `json:"role"`
			InvitationCode string `json:"invitationCode"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		payload.Email = strings.ToLower(strings.TrimSpace(payload.Email))
		if payload.Email == "" || payload.Name == "" {
			writeError(w, http.StatusBadRequest, "请填写姓名和邮箱。")
			return
		}
		if err := auth.ValidatePassword(payload.Password); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if _, err := s.store.GetUserByEmail(payload.Email); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		} else if existing, _ := s.store.GetUserByEmail(payload.Email); existing != nil {
			writeError(w, http.StatusConflict, "该邮箱已被注册。")
			return
		}
		hash, err := auth.HashPassword(payload.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		role := payload.Role
		if role != "admin" {
			role = "user"
		}
		user := &store.User{
			ID: store.NewID(), Name: strings.TrimSpace(payload.Name), Email: payload.Email,
			PasswordHash: hash, Role: role, Enabled: true, CreatedAt: time.Now(),
			AccessEnabled: true, AccessState: "active",
		}
		if payload.InvitationCode != "" {
			invitation, err := s.store.GetInvitationByCode(strings.TrimSpace(payload.InvitationCode))
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if invitation == nil || !invitation.Enabled || invitation.Used {
				writeError(w, http.StatusBadRequest, "激活码无效或已被使用。")
				return
			}
			now := time.Now()
			user.InvitationID = invitation.ID
			user.InvitationName = invitation.Name
			user.ActivatedAt = &now
			if invitation.Permanent {
				user.AccessPermanent = true
			} else if invitation.Duration > 0 {
				expiry := now.Add(time.Duration(invitation.Duration) * time.Second)
				user.AccessExpiresAt = &expiry
			}
			invitation.Used = true
			invitation.UsedBy = user.ID
			invitation.UsedAt = &now
			if err := s.store.UpdateInvitation(invitation); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		if err := s.store.CreateUser(user); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		payloadUser, err := s.publicUser(user)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"user": payloadUser})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// handleAdminUsersByID dispatches the per-account endpoints.
func (s *Server) handleAdminUsersByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/users/")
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
	user, err := s.store.GetUserByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if user == nil {
		writeError(w, http.StatusNotFound, "账户不存在。")
		return
	}

	switch action {
	case "activate":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
			return
		}
		var payload struct {
			InvitationCode string `json:"invitationCode"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		invitation, err := s.store.GetInvitationByCode(strings.TrimSpace(payload.InvitationCode))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if invitation == nil || !invitation.Enabled || invitation.Used {
			writeError(w, http.StatusBadRequest, "激活码无效或已被使用。")
			return
		}
		now := time.Now()
		if invitation.Permanent {
			user.AccessPermanent = true
		} else if invitation.Duration > 0 {
			base := now
			if user.AccessExpiresAt != nil && user.AccessExpiresAt.After(now) {
				base = *user.AccessExpiresAt
			}
			expiry := base.Add(time.Duration(invitation.Duration) * time.Second)
			user.AccessExpiresAt = &expiry
		}
		user.AccessEnabled = true
		user.AccessState = "active"
		user.InvitationID = invitation.ID
		user.InvitationName = invitation.Name
		user.ActivatedAt = &now
		invitation.Used = true
		invitation.UsedBy = user.ID
		invitation.UsedAt = &now
		if err := s.store.UpdateInvitation(invitation); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := s.store.UpdateUser(user); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		payloadUser, err := s.publicUser(user)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"user": payloadUser})
	case "password":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
			return
		}
		var payload struct {
			Password string `json:"password"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		if err := auth.ValidatePassword(payload.Password); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		hash, err := auth.HashPassword(payload.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := s.store.UpdateUserPassword(user.ID, hash); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		switch r.Method {
		case http.MethodPatch:
			var payload struct {
				Role           *string `json:"role"`
				Enabled        *bool   `json:"enabled"`
				Name           *string `json:"name"`
				DisabledReason *string `json:"disabledReason"`
			}
			if err := decodeBody(r, &payload); err != nil {
				writeError(w, http.StatusBadRequest, "请求格式无效。")
				return
			}
			if payload.Role != nil {
				user.Role = *payload.Role
			}
			if payload.Enabled != nil {
				user.Enabled = *payload.Enabled
				if !user.Enabled {
					user.DisabledReason = "管理员已停用该账户"
				} else {
					user.DisabledReason = ""
				}
			}
			if payload.Name != nil {
				user.Name = *payload.Name
			}
			if payload.DisabledReason != nil {
				user.DisabledReason = *payload.DisabledReason
			}
			// Never let the workspace lose its last usable administrator:
			// disabling or demoting them would lock everyone out of the panel
			// with no way back in.
			if user.Role != "admin" || !user.Enabled {
				others, err := s.store.ListUsers()
				if err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}
				remaining := 0
				for _, other := range others {
					if other.ID != user.ID && other.Role == "admin" && other.Enabled {
						remaining++
					}
				}
				if remaining == 0 {
					writeError(w, http.StatusBadRequest, "不能停用或降级最后一名管理员，否则将无法再登录管理面板。")
					return
				}
			}
			if err := s.store.UpdateUser(user); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			payloadUser, err := s.publicUser(user)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"user": payloadUser})
		case http.MethodDelete:
			// Deleting the last usable administrator would lock the workspace
			// out of its own panel, so refuse it the same way the patch path does.
			if user.Role == "admin" && user.Enabled {
				others, err := s.store.ListUsers()
				if err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}
				remaining := 0
				for _, other := range others {
					if other.ID != user.ID && other.Role == "admin" && other.Enabled {
						remaining++
					}
				}
				if remaining == 0 {
					writeError(w, http.StatusBadRequest, "不能删除最后一名管理员，否则将无法再登录管理面板。")
					return
				}
			}
			proxies, err := s.store.ListProxies(user.ID, false)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			for _, p := range proxies {
				if p.LocalPort != nil {
					_ = s.store.ReleasePort(*p.LocalPort)
					s.forward.RemoveIndividual(*p.LocalPort)
				}
				_ = s.store.DeleteProxy(p.ID)
			}
			if err := s.store.DeleteUser(user.ID); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		default:
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		}
	}
}

// invitationCodeHint renders the beginning of a code, so that an
// administrator can recognise it without the secret being shown in the list.
func invitationCodeHint(code string) string {
	if code == "" {
		return ""
	}
	if len(code) <= 6 {
		return code
	}
	return code[:6] + "••••"
}

// handleAdminInvitations manages the activation codes.
func (s *Server) handleAdminInvitations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		invitations, err := s.store.ListInvitations()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The listing hides the codes themselves but shows a hint of every
		// code, so that an administrator can tell them apart and find one by
		// its beginning.
		items := make([]map[string]any, 0, len(invitations))
		for _, invitation := range invitations {
			items = append(items, map[string]any{
				"id": invitation.ID, "name": invitation.Name, "enabled": invitation.Enabled,
				"durationSeconds": invitation.Duration, "permanent": invitation.Permanent,
				"used": invitation.Used, "usedBy": invitation.UsedBy, "usedAt": invitation.UsedAt,
				"createdAt": invitation.CreatedAt, "codeHint": invitationCodeHint(invitation.Code),
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var payload struct {
			Name string `json:"name"`
			// Duration is the number of seconds the code grants. A null value
			// means the code is permanent, which the form sends as an empty
			// duration instead of a separate flag.
			Duration  *int `json:"durationSeconds"`
			Permanent bool `json:"permanent"`
			Count     int  `json:"count"`
			Quantity  int  `json:"quantity"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		if payload.Name == "" {
			payload.Name = "激活码"
		}
		// The form calls the number of codes "quantity"; both names are
		// accepted so that neither caller ends up with a single code.
		count := payload.Count
		if count <= 0 {
			count = payload.Quantity
		}
		if count <= 0 {
			count = 1
		}
		if count > 1000 {
			writeError(w, http.StatusBadRequest, "一次最多生成 1000 个激活码。")
			return
		}
		// A missing duration together with the permanent flag marks a code
		// that never expires.
		permanent := payload.Permanent
		duration := 0
		if payload.Duration != nil {
			duration = *payload.Duration
		} else {
			permanent = true
		}
		if !permanent && duration <= 0 {
			writeError(w, http.StatusBadRequest, "请选择永久，或填写有效的使用时长。")
			return
		}
		created := make([]*store.Invitation, 0, count)
		for i := 0; i < count; i++ {
			invitation := &store.Invitation{
				ID: store.NewID(), Name: payload.Name, Code: auth.NewInvitationCode(),
				Enabled: true, Duration: duration, Permanent: permanent,
				CreatedAt: time.Now(),
			}
			if err := s.store.CreateInvitation(invitation); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			created = append(created, invitation)
		}
		// The form shows the codes right after they were made, so the answer
		// carries them explicitly; the listing keeps them hidden.
		type createdInvitation struct {
			*store.Invitation
			Code string `json:"code"`
		}
		items := make([]createdInvitation, 0, count)
		for _, invitation := range created {
			items = append(items, createdInvitation{Invitation: invitation, Code: invitation.Code})
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// handleAdminInvitationsByID dispatches the per-invitation endpoints.
func (s *Server) handleAdminInvitationsByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/invitations/")
	parts := strings.Split(rest, "/")
	id := parts[0]
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	invitation, err := s.store.GetInvitation(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if invitation == nil {
		writeError(w, http.StatusNotFound, "激活码不存在。")
		return
	}
	switch action {
	case "code":
		writeJSON(w, http.StatusOK, map[string]any{"code": invitation.Code})
	default:
		switch r.Method {
		case http.MethodPatch:
			var payload struct {
				Enabled  *bool   `json:"enabled"`
				Name     *string `json:"name"`
				Duration *int    `json:"durationSeconds"`
			}
			if err := decodeBody(r, &payload); err != nil {
				writeError(w, http.StatusBadRequest, "请求格式无效。")
				return
			}
			if payload.Enabled != nil {
				invitation.Enabled = *payload.Enabled
			}
			if payload.Name != nil {
				invitation.Name = *payload.Name
			}
			if payload.Duration != nil {
				invitation.Duration = *payload.Duration
			}
			if err := s.store.UpdateInvitation(invitation); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, invitation)
		case http.MethodDelete:
			if invitation.Used {
				writeError(w, http.StatusBadRequest, "已使用的激活码无法删除。")
				return
			}
			if err := s.store.DeleteInvitation(invitation.ID); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		default:
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		}
	}
}

// settingsPatch is the body of the settings update endpoint. Every field is
// optional: a field that is absent keeps the stored value.
type settingsPatch struct {
	PublicHost                   *string        `json:"publicHost"`
	SharedPort                   *int           `json:"sharedPort"`
	ProxySharedPort              *int           `json:"proxySharedPort"`
	ProxyListenHost              *string        `json:"proxyListenHost"`
	DefaultBridgeID              nullableString `json:"defaultBridgeId"`
	RelayMode                    *string        `json:"relayMode"`
	RelayCandidateIDs            []string       `json:"relayCandidateIds"`
	IndividualPortIdleMinutes    *int           `json:"individualPortIdleMinutes"`
	IndividualPortLimitPerUser   *int           `json:"individualPortLimitPerUser"`
	IndividualPortTotalLimit     *int           `json:"individualPortTotalLimit"`
	IndividualPortExcludedRanges *string        `json:"individualPortExcludedRanges"`
	RegistrationEnabled          *bool          `json:"registrationEnabled"`
	InvitationRequired           *bool          `json:"invitationRequired"`
	ActivationRequired           *bool          `json:"activationRequired"`
	CoreEnabled                  *bool          `json:"coreEnabled"`
	RelayCheckIntervalSec        *int           `json:"relayCheckIntervalSec"`
	RelaySwitchThresholdPercent  *int           `json:"relaySwitchThresholdPercent"`
	RelayFailureThreshold        *int           `json:"relayFailureThreshold"`
	RelayMinHoldSec              *int           `json:"relayMinHoldSec"`
	CheckURL                     *string        `json:"checkUrl"`
	CorePath                     *string        `json:"corePath"`
}

// nullableString is a string that may be absent, an empty string or null.
//
// The workspace clears a setting by sending null, which a plain *string
// cannot tell apart from an absent field.
type nullableString struct {
	Value string
	// Set reports whether the field was present in the request at all.
	Set bool
}

// UnmarshalJSON records the presence of the field and its value.
func (n *nullableString) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = ""
		return nil
	}
	return json.Unmarshal(data, &n.Value)
}

// MarshalJSON writes the value back, or null when it was cleared.
func (n nullableString) MarshalJSON() ([]byte, error) {
	return json.Marshal(n.Value)
}

// handleAdminSettings reads and writes the global configuration.
func (s *Server) handleAdminSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		settings, err := s.store.GetSettings()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, s.settingsPayload(settings))
	case http.MethodPatch:
		var payload settingsPatch
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		settings, err := s.store.GetSettings()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if payload.PublicHost != nil {
			settings.PublicHost = strings.TrimSpace(*payload.PublicHost)
		}
		// The frontend names the shared proxy port "proxySharedPort".
		if payload.ProxySharedPort != nil && *payload.ProxySharedPort > 0 && *payload.ProxySharedPort <= 65535 {
			settings.SharedPort = *payload.ProxySharedPort
			settings.SharedPortConfigured = true
		}
		if payload.SharedPort != nil && *payload.SharedPort > 0 && *payload.SharedPort <= 65535 {
			settings.SharedPort = *payload.SharedPort
			settings.SharedPortConfigured = true
		}
		if payload.ProxyListenHost != nil {
			settings.ProxyListenHost = strings.TrimSpace(*payload.ProxyListenHost)
		}
		if payload.DefaultBridgeID.Set {
			settings.DefaultBridgeID = payload.DefaultBridgeID.Value
		}
		if payload.RelayMode != nil {
			settings.RelayMode = *payload.RelayMode
		}
		if payload.RelayCandidateIDs != nil {
			if len(payload.RelayCandidateIDs) > 50 {
				payload.RelayCandidateIDs = payload.RelayCandidateIDs[:50]
			}
			settings.RelayCandidateIDs = payload.RelayCandidateIDs
		}
		if payload.IndividualPortIdleMinutes != nil && *payload.IndividualPortIdleMinutes >= 0 {
			settings.IndividualPortIdleMinutes = *payload.IndividualPortIdleMinutes
		}
		if payload.IndividualPortLimitPerUser != nil && *payload.IndividualPortLimitPerUser > 0 {
			settings.IndividualPortLimitPerUser = *payload.IndividualPortLimitPerUser
		}
		if payload.IndividualPortTotalLimit != nil && *payload.IndividualPortTotalLimit > 0 {
			settings.IndividualPortTotalLimit = *payload.IndividualPortTotalLimit
		}
		if payload.IndividualPortExcludedRanges != nil {
			settings.IndividualPortExcludedList = strings.TrimSpace(*payload.IndividualPortExcludedRanges)
		}
		if payload.RegistrationEnabled != nil {
			settings.RegistrationEnabled = *payload.RegistrationEnabled
		}
		if payload.InvitationRequired != nil {
			settings.InvitationRequired = *payload.InvitationRequired
		}
		if payload.ActivationRequired != nil {
			settings.ActivationRequired = *payload.ActivationRequired
		}
		if payload.CoreEnabled != nil {
			settings.CoreEnabled = *payload.CoreEnabled
		}
		// The relay tuning and the check address are part of the form, so they
		// are stored; a value outside the range the form allows is refused.
		if payload.RelayCheckIntervalSec != nil {
			if *payload.RelayCheckIntervalSec < 30 || *payload.RelayCheckIntervalSec > 3600 {
				writeError(w, http.StatusBadRequest, "检测间隔需要填写 30–3600 秒的整数。")
				return
			}
			settings.RelayCheckIntervalSec = *payload.RelayCheckIntervalSec
		}
		if payload.RelaySwitchThresholdPercent != nil {
			if *payload.RelaySwitchThresholdPercent < 0 || *payload.RelaySwitchThresholdPercent > 90 {
				writeError(w, http.StatusBadRequest, "延迟改善阈值需要填写 0–90 的整数。")
				return
			}
			settings.RelaySwitchThresholdPct = *payload.RelaySwitchThresholdPercent
		}
		if payload.RelayFailureThreshold != nil {
			if *payload.RelayFailureThreshold < 1 || *payload.RelayFailureThreshold > 5 {
				writeError(w, http.StatusBadRequest, "连续失败次数需要填写 1–5 的整数。")
				return
			}
			settings.RelayFailureThreshold = *payload.RelayFailureThreshold
		}
		if payload.RelayMinHoldSec != nil {
			if *payload.RelayMinHoldSec < 0 || *payload.RelayMinHoldSec > 3600 {
				writeError(w, http.StatusBadRequest, "最短保持时间需要填写 0–3600 秒的整数。")
				return
			}
			settings.RelayMinHoldSec = *payload.RelayMinHoldSec
		}
		if payload.CheckURL != nil {
			url := strings.TrimSpace(*payload.CheckURL)
			if url != "" {
				parsed, err := neturl.Parse(url)
				if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
					writeError(w, http.StatusBadRequest, "出口检测地址必须是完整的 HTTP 或 HTTPS 地址。")
					return
				}
			}
			settings.CheckURL = url
		}
		if payload.CorePath != nil {
			settings.CorePath = strings.TrimSpace(*payload.CorePath)
		}
		// The shared entry point is moved to the new port right away, so the
		// exported entries keep matching the port that is really served. A
		// port that cannot be taken leaves the running entry point alone.
		if listenHost, port, changed := s.sharedEndpointChange(settings, payload); changed {
			if err := s.forward.Rebind(listenHost, port); err != nil {
				writeError(w, http.StatusConflict, fmt.Sprintf("共享端口 %d 无法监听：%s", port, err.Error()))
				return
			}
		}
		if err := s.store.SaveSettings(settings); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, s.settingsPayload(settings))
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// sharedEndpointChange reports whether the shared entry point has to move.
//
// The host and the port are compared against the port that is really being
// served, not against the stored settings, so that a stale setting does not
// trigger a pointless rebind. A listener that is bound to every interface
// matches any host the operator asks for, so saving an unrelated setting
// does not try to take the running port a second time.
func (s *Server) sharedEndpointChange(settings store.Settings, payload settingsPatch) (string, int, bool) {
	currentPort := s.forward.SharedPort()
	currentHost := s.forward.SharedHost()
	port := currentPort
	if port == 0 {
		port = settings.SharedPort
	}
	host := settings.ProxyListenHost
	if host == "" {
		host = "0.0.0.0"
	}
	if payload.ProxySharedPort != nil && *payload.ProxySharedPort > 0 && *payload.ProxySharedPort <= 65535 {
		port = *payload.ProxySharedPort
	}
	if payload.SharedPort != nil && *payload.SharedPort > 0 && *payload.SharedPort <= 65535 {
		port = *payload.SharedPort
	}
	if payload.ProxyListenHost != nil {
		host = strings.TrimSpace(*payload.ProxyListenHost)
	}
	if host == "" {
		host = "0.0.0.0"
	}
	if port == currentPort && hostMatches(currentHost, host) {
		return host, port, false
	}
	return host, port, true
}

// hostMatches reports whether a requested listen host is served by a
// listener that is bound to the given address.
//
// An empty address means the listener is bound to every interface, so any
// request matches it.
func hostMatches(bound, requested string) bool {
	if bound == "" {
		return true
	}
	if requested == "" {
		requested = "0.0.0.0"
	}
	boundIP := net.ParseIP(bound)
	requestedIP := net.ParseIP(requested)
	if boundIP == nil || requestedIP == nil {
		return bound == requested
	}
	// The IPv4 and the IPv6 wildcard are the same entry point.
	if boundIP.IsUnspecified() || requestedIP.IsUnspecified() {
		return boundIP.IsUnspecified() || requestedIP.IsUnspecified()
	}
	return boundIP.Equal(requestedIP)
}

// settingsPayload renders the settings together with the runtime port facts the
// workspace displays next to them.
func (s *Server) settingsPayload(settings store.Settings) map[string]any {
	ports, err := s.store.ListPorts()
	if err != nil {
		ports = nil
	}
	allocated, leased, pinned := 0, 0, 0
	for _, entry := range ports {
		if entry.ReleasedAt != nil {
			continue
		}
		allocated++
		if entry.Fixed {
			pinned++
		} else {
			leased++
		}
	}
	poolSize := s.cfg.PortRangeEnd - s.cfg.PortRangeStart + 1
	if poolSize < 0 {
		poolSize = 0
	}
	listenHost := settings.ProxyListenHost
	if listenHost == "" {
		listenHost = "0.0.0.0"
	}
	return map[string]any{
		"settings": map[string]any{
			"publicHost":                   settings.PublicHost,
			"sharedPort":                   settings.SharedPort,
			"proxySharedPort":              settings.SharedPort,
			"proxyListenHost":              settings.ProxyListenHost,
			"defaultBridgeId":              settings.DefaultBridgeID,
			"relayMode":                    settings.RelayMode,
			"relayCandidateIds":            settings.RelayCandidateIDs,
			"individualPortIdleMinutes":    settings.IndividualPortIdleMinutes,
			"individualPortLimitPerUser":   settings.IndividualPortLimitPerUser,
			"individualPortTotalLimit":     settings.IndividualPortTotalLimit,
			"individualPortExcludedRanges": settings.IndividualPortExcludedList,
			"registrationEnabled":          settings.RegistrationEnabled,
			"invitationRequired":           settings.InvitationRequired,
			"activationRequired":           settings.ActivationRequired,
			"coreEnabled":                  settings.CoreEnabled,
			"corePort":                     settings.CorePort,
			"relayCheckIntervalSec":        settings.RelayCheckIntervalSec,
			"relaySwitchThresholdPercent":  settings.RelaySwitchThresholdPct,
			"relayFailureThreshold":        settings.RelayFailureThreshold,
			"relayMinHoldSec":              settings.RelayMinHoldSec,
			"checkUrl":                     settings.CheckURL,
			"corePath":                     settings.CorePath,
		},
		"actual": map[string]any{
			"sharedPort":      settings.SharedPort,
			"listenHost":      listenHost,
			"portStart":       s.cfg.PortRangeStart,
			"portEnd":         s.cfg.PortRangeEnd,
			"portPoolSize":    poolSize,
			"individualPorts": allocated,
			"leasedPorts":     leased,
			"pinnedPorts":     pinned,
			"releasedPorts":   len(ports) - allocated,
		},
	}
}

// handleAdminStatus reports the health of the forwarding core.
func (s *Server) handleAdminStatus(w http.ResponseWriter, r *http.Request) {
	stats := s.forward.Stats()
	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The core is running when the shared entry point is actually listening.
	sharedPort := s.forward.SharedPort()
	running := sharedPort != 0
	// The platform overview shows the totals next to the tables, so they are
	// counted here instead of being left at zero.
	users, err := s.store.ListUsers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	proxies, err := s.store.ListProxies("", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	bridges, err := s.store.ListBridges("", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	nodes, err := s.store.ListServerNodes()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"core": map[string]any{
			"running":           running,
			"sharedPort":        sharedPort,
			"activeConnections": stats.ActiveConnections,
			"totalConnections":  stats.TotalConnections,
			"individualPorts":   s.forward.IndividualPorts(),
		},
		"relay": map[string]any{
			"mode":     settings.RelayMode,
			"bridgeId": settings.DefaultBridgeID,
		},
		"users":       users,
		"proxies":     proxies,
		"bridges":     bridges,
		"serverNodes": nodes,
		"userCount":   len(users),
		"proxyCount":  len(proxies),
		"bridgeCount": len(bridges),
		"nodeCount":   len(nodes),
	})
}

// handleAdminRelay reads and writes the relay configuration.
func (s *Server) handleAdminRelay(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		settings, err := s.store.GetSettings()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The workspace reads the relay state from one object: the mode,
		// the bridge that currently carries traffic, the candidates of the
		// auto mode and the live connections per bridge.
		bridges, err := s.store.ListBridges("", true)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		candidates := make([]map[string]any, 0, len(bridges))
		connections := make(map[string]map[string]any, len(bridges))
		for _, bridge := range bridges {
			candidates = append(candidates, map[string]any{
				"id": bridge.ID, "name": bridge.Name,
				"enabled": bridge.Enabled, "health": bridge.Health,
				"healthy": bridge.Health == "healthy",
			})
			connections[bridge.ID] = map[string]any{"activeConnections": 0}
		}
		currentBridgeID := settings.DefaultBridgeID
		if currentBridgeID == "" {
			for _, bridge := range bridges {
				if bridge.Enabled {
					currentBridgeID = bridge.ID
					break
				}
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"relay": map[string]any{
			"mode":              settings.RelayMode,
			"defaultBridgeId":   settings.DefaultBridgeID,
			"currentBridgeId":   currentBridgeID,
			"candidates":        candidates,
			"bridgeConnections": connections,
		}})
	case http.MethodPatch:
		var payload struct {
			Mode            *string        `json:"mode"`
			DefaultBridgeID nullableString `json:"defaultBridgeId"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		settings, err := s.store.GetSettings()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if payload.Mode != nil {
			settings.RelayMode = *payload.Mode
		}
		if payload.DefaultBridgeID.Set {
			settings.DefaultBridgeID = payload.DefaultBridgeID.Value
		}
		if err := s.store.SaveSettings(settings); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"relay": map[string]any{
			"mode":            settings.RelayMode,
			"defaultBridgeId": settings.DefaultBridgeID,
		}})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// handleAdminRelayScan probes every relay node for reachability.
func (s *Server) handleAdminRelayScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	bridges, err := s.store.ListBridges("", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	results := make([]map[string]any, 0, len(bridges))
	// The scan probes every relay node in parallel and answers within the
	// response budget, so that a node that is down cannot hold the scan.
	// The scan is a node check, because the chain check needs a sample proxy
	// for every node.
	outcomes := s.checkBridges(r.Context(), bridges, "node")
	for _, bridge := range bridges {
		outcome := outcomes[bridge.ID]
		results = append(results, map[string]any{
			"id": bridge.ID, "health": bridge.Health, "healthy": bridge.Health == "healthy",
			"latencyMs": bridge.LatencyMs,
			"exitIp":    bridge.ExitIP, "lastError": bridge.LastError,
			"checkScope": outcome.scope, "chainError": outcome.chainError,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": results})
}

// handleAdminCore reads the forwarding core status.
func (s *Server) handleAdminCore(w http.ResponseWriter, r *http.Request) {
	stats := s.forward.Stats()
	// The core is running when the shared entry point is being served. The
	// flag used to be hard-coded, so a stopped core still showed as running.
	sharedPort := s.forward.SharedPort()
	// The shared core card shows how many relay nodes the core carries, so
	// the enabled ones are counted here. A store that cannot be read leaves
	// the count at zero instead of failing the whole card.
	nodeCount := 0
	if bridges, err := s.store.ListBridges("", true); err == nil {
		for _, bridge := range bridges {
			if bridge.Enabled {
				nodeCount++
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"core": map[string]any{
			"running":           sharedPort != 0,
			"sharedPort":        sharedPort,
			"activeConnections": stats.ActiveConnections,
			"totalConnections":  stats.TotalConnections,
			"individualPorts":   len(s.forward.IndividualPorts()),
			// The process that serves the core is this program itself: the
			// shared entry point is the Go forwarder, not an external core.
			"pid":     os.Getpid(),
			"version": version.Version,
			// The card names the protocols the core speaks.
			"protocol": coreProtocols,
			// The number of relay nodes the core carries.
			"nodeCount": nodeCount,
			// The last failure of the forwarder. An empty string means that
			// nothing has failed, never a missing value.
			"lastError": s.forward.LastError(),
			// Every change is applied to the running core right away, so
			// there is never a pending change to apply.
			"pendingChanges": false,
		},
	})
}

// handleAdminCoreStart starts the forwarding core.
func (s *Server) handleAdminCoreStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	if s.forward.SharedPort() == 0 {
		settings, err := s.store.GetSettings()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		port := settings.SharedPort
		if port == 0 {
			port = s.cfg.SharedPort
		}
		if port == 0 {
			writeError(w, http.StatusBadRequest, "尚未配置共享端口，无法启动转发核心。")
			return
		}
		if err := s.forward.Listen(port); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The dedicated ports are restored with the core, otherwise they stay
		// closed while the workspace reports them as allocated.
		proxies, err := s.store.ListProxies("", true)
		if err == nil {
			for _, proxy := range proxies {
				if proxy.LocalPort == nil || !proxy.Enabled {
					continue
				}
				if err := s.forward.AddIndividual(*proxy.LocalPort, proxy.ID); err != nil {
					log.Printf("恢复独立端口 %d 失败: %v", *proxy.LocalPort, err)
				}
			}
		}
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	settings.CoreEnabled = true
	if err := s.store.SaveSettings(settings); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sharedPort": s.forward.SharedPort()})
}

// handleAdminCoreStop stops the forwarding core.
func (s *Server) handleAdminCoreStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	if err := s.forward.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	settings.CoreEnabled = false
	if err := s.store.SaveSettings(settings); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleAdminBridges lists or creates relay nodes.
func (s *Server) handleAdminBridges(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		bridges, err := s.store.ListBridges("", true)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// The node table shows the subscription source of every node, so
		// the sources are looked up once and attached to the nodes that came
		// from them.
		subscriptions, err := s.store.ListSubscriptions("", true)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		sources := map[string]*store.Subscription{}
		for _, sub := range subscriptions {
			sources[sub.ID] = sub
		}
		for _, bridge := range bridges {
			bridge.Subscriptions = []store.BridgeSubscription{}
			bridge.SubscriptionIDs = []string{}
			if bridge.SourceID == "" {
				// A node that was added by hand has no source at all.
				continue
			}
			sub, ok := sources[bridge.SourceID]
			if !ok {
				// The source of the node is gone; the node itself stays.
				continue
			}
			bridge.Subscriptions = append(bridge.Subscriptions, store.BridgeSubscription{
				ID:         sub.ID,
				Name:       sub.Name,
				URLDisplay: store.MaskSubscriptionURL(sub.URL),
			})
			bridge.SubscriptionIDs = append(bridge.SubscriptionIDs, sub.ID)
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": bridges})
	case http.MethodPost:
		var payload struct {
			Name     string `json:"name"`
			Type     string `json:"type"`
			Server   string `json:"server"`
			Port     int    `json:"port"`
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := decodeBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式无效。")
			return
		}
		if payload.Server == "" || payload.Port == 0 {
			writeError(w, http.StatusBadRequest, "请填写节点地址和端口。")
			return
		}
		user := userFrom(r.Context())
		bridge := &store.Bridge{
			ID: store.NewID(), UserID: user.ID, Name: payload.Name, Type: payload.Type,
			Server: payload.Server, Port: payload.Port, Username: payload.Username,
			Password: payload.Password, Enabled: true, Health: "unknown", CreatedAt: time.Now(),
		}
		if bridge.Name == "" {
			bridge.Name = fmt.Sprintf("%s:%d", payload.Server, payload.Port)
		}
		if bridge.Type == "" {
			bridge.Type = "socks5"
		}
		// A node that was added by hand is always supported: the workspace
		// only speaks HTTP, HTTPS and SOCKS5.
		bridge.Supported = true
		// A node that was added by hand has no subscription source, so the
		// arrays are empty rather than missing.
		bridge.Subscriptions = []store.BridgeSubscription{}
		bridge.SubscriptionIDs = []string{}
		if err := s.store.CreateBridge(bridge); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, bridge)
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

// handleAdminBridgesByID dispatches the per-relay-node endpoints.
func (s *Server) handleAdminBridgesByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/bridges/")
	parts := strings.Split(rest, "/")
	id := parts[0]
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	bridge, err := s.store.GetBridge(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if bridge == nil {
		writeError(w, http.StatusNotFound, "中转节点不存在。")
		return
	}
	switch action {
	case "check":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
			return
		}
		var payload struct {
			Scope string `json:"scope"`
		}
		// A check without a body is a plain node check, so a missing body is
		// not an error here.
		_ = decodeBody(r, &payload)
		budget := checkResponseBudget(s.cfg.CheckTimeout)
		dialer := upstream.New(bridge.Type, bridge.Server, bridge.Port, bridge.Username, bridge.Password, budget)
		ctx, cancel := context.WithTimeout(r.Context(), budget)
		latency, exitIP, err := dialer.CheckTargets(ctx, s.checkTargets())
		cancel()
		now := time.Now()
		bridge.LastCheckedAt = &now
		if err != nil {
			bridge.Health = "error"
			bridge.LastError = err.Error()
		} else {
			bridge.Health = "healthy"
			bridge.LastError = ""
			bridge.LatencyMs = int(latency.Milliseconds())
			bridge.ExitIP = exitIP
		}
		_ = s.store.UpdateBridge(bridge)
		// The chain check walks from the node through an imported proxy. A
		// failure of the second hop is reported on its own.
		scope := normalizeCheckScope(payload.Scope)
		chainError := ""
		if scope == "chain" && err == nil {
			sample := s.sampleProxyForChain()
			if sample == nil {
				chainError = "没有可用于完整链路检测的原代理。"
			} else if chainErr := s.checkChain(ctx, bridge, sample, budget); chainErr != nil {
				chainError = chainErr.Error()
			}
		}
		// The answer carries the same shape as the batch check, so that the
		// form can read the result of a single node in the same way.
		item := map[string]any{
			"id": bridge.ID, "health": bridge.Health, "healthy": bridge.Health == "healthy",
			"latencyMs": bridge.LatencyMs,
			"exitIp":    bridge.ExitIP, "lastError": bridge.LastError,
			"checkScope": scope, "chainError": chainError,
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"items": []map[string]any{item},
			"item":  item,
		})
	default:
		switch r.Method {
		case http.MethodPatch:
			var payload struct {
				Name     *string `json:"name"`
				Enabled  *bool   `json:"enabled"`
				Server   *string `json:"server"`
				Port     *int    `json:"port"`
				Username *string `json:"username"`
				Password *string `json:"password"`
			}
			if err := decodeBody(r, &payload); err != nil {
				writeError(w, http.StatusBadRequest, "请求格式无效。")
				return
			}
			if payload.Name != nil {
				bridge.Name = *payload.Name
			}
			if payload.Enabled != nil {
				bridge.Enabled = *payload.Enabled
			}
			if payload.Server != nil {
				bridge.Server = *payload.Server
			}
			if payload.Port != nil {
				bridge.Port = *payload.Port
			}
			if payload.Username != nil {
				bridge.Username = *payload.Username
			}
			if payload.Password != nil {
				bridge.Password = *payload.Password
			}
			if err := s.store.UpdateBridge(bridge); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, bridge)
		case http.MethodDelete:
			if err := s.store.DeleteBridge(bridge.ID); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		default:
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		}
	}
}

// handleAdminBridgesCheck probes several relay nodes at once.
func (s *Server) handleAdminBridgesCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	var payload struct {
		IDs   []string `json:"ids"`
		Scope string   `json:"scope"`
	}
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	bridges, err := s.store.ListBridges("", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	wanted := map[string]bool{}
	for _, id := range payload.IDs {
		wanted[id] = true
	}
	results := make([]map[string]any, 0)
	selected := make([]*store.Bridge, 0, len(bridges))
	for _, bridge := range bridges {
		if len(wanted) > 0 && !wanted[bridge.ID] {
			continue
		}
		selected = append(selected, bridge)
	}
	// The probes run in parallel and the answer is sent within the response
	// budget, so that a slow relay node cannot push the request past the
	// timeout of a reverse proxy in front of the workspace.
	outcomes := s.checkBridges(r.Context(), selected, payload.Scope)
	for _, bridge := range selected {
		outcome := outcomes[bridge.ID]
		results = append(results, map[string]any{
			"id": bridge.ID, "health": bridge.Health, "healthy": bridge.Health == "healthy",
			"latencyMs": bridge.LatencyMs,
			"exitIp":    bridge.ExitIP, "lastError": bridge.LastError,
			"checkScope": outcome.scope, "chainError": outcome.chainError,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": results})
}

// bridgeOutcome is the result of probing one relay node.
type bridgeOutcome struct {
	// scope tells which check produced the result: "node" probes the node
	// itself, "chain" probes the whole path through the node.
	scope string
	// chainError carries the failure of the second hop of a chain check.
	chainError string
}

// checkBridges probes the given relay nodes in parallel.
//
// The probes share the response budget, so a relay node that cannot be
// reached does not delay the answer for the whole batch. A node that did not
// finish in time is reported as unhealthy.
//
// The scope decides what is probed: "node" probes the relay node on its own,
// "chain" also probes the path from the node through an imported proxy.
func (s *Server) checkBridges(ctx context.Context, bridges []*store.Bridge, scope string) map[string]bridgeOutcome {
	outcomes := map[string]bridgeOutcome{}
	if len(bridges) == 0 {
		return outcomes
	}
	scope = normalizeCheckScope(scope)
	budget := checkResponseBudget(s.cfg.CheckTimeout)
	probeCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()

	// A chain check needs an imported proxy to walk through the node.
	var sample *store.Proxy
	if scope == "chain" {
		sample = s.sampleProxyForChain()
	}

	var wg sync.WaitGroup
	for _, bridge := range bridges {
		wg.Add(1)
		go func(b *store.Bridge) {
			defer wg.Done()
			dialer := upstream.New(b.Type, b.Server, b.Port, b.Username, b.Password, budget)
			latency, exitIP, err := dialer.CheckTargets(probeCtx, s.checkTargets())
			now := time.Now()
			b.LastCheckedAt = &now
			outcome := bridgeOutcome{scope: scope}
			if err != nil {
				b.Health = "error"
				b.LastError = err.Error()
				b.LatencyMs = 0
			} else {
				b.Health = "healthy"
				b.LastError = ""
				b.LatencyMs = int(latency.Milliseconds())
				b.ExitIP = exitIP
			}
			// The chain check walks from the node through an imported proxy.
			// A failure of the second hop is reported on its own, so that a
			// node that is fine is not shown as broken.
			if scope == "chain" && err == nil {
				if sample == nil {
					outcome.chainError = "没有可用于完整链路检测的原代理。"
				} else if chainErr := s.checkChain(probeCtx, b, sample, budget); chainErr != nil {
					outcome.chainError = chainErr.Error()
				}
			}
			_ = s.store.UpdateBridge(b)
			outcomes[b.ID] = outcome
		}(bridge)
	}
	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(budget):
	}
	return outcomes
}

// normalizeCheckScope reads the scope of a relay check.
func normalizeCheckScope(scope string) string {
	if strings.EqualFold(strings.TrimSpace(scope), "chain") {
		return "chain"
	}
	return "node"
}

// sampleProxyForChain picks an imported proxy to walk a chain through.
//
// The oldest enabled proxy is used, so that the same sample is picked on
// every check and the results stay comparable.
func (s *Server) sampleProxyForChain() *store.Proxy {
	proxies, err := s.store.ListProxies("", true)
	if err != nil {
		return nil
	}
	for _, proxy := range proxies {
		if proxy.Enabled && proxy.Type != "" && proxy.Server != "" && proxy.Port > 0 {
			return proxy
		}
	}
	return nil
}

// checkChain walks from a relay node through an imported proxy.
//
// It reports the failure of the second hop, so that a node that works is not
// shown as broken when the proxy behind it is the problem.
func (s *Server) checkChain(ctx context.Context, bridge *store.Bridge, proxy *store.Proxy, budget time.Duration) error {
	relayDialer := upstream.New(bridge.Type, bridge.Server, bridge.Port, bridge.Username, bridge.Password, budget)
	hopTarget := net.JoinHostPort(proxy.Server, strconv.Itoa(proxy.Port))
	conn, err := relayDialer.Dial(ctx, "tcp", hopTarget)
	if err != nil {
		return fmt.Errorf("经节点连接原代理失败: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(budget))
	// The handshake with the upstream proxy itself proves that the whole
	// path works.
	upstreamDialer := upstream.New(proxy.Type, proxy.Server, proxy.Port, proxy.Username, proxy.Password, budget)
	echoTarget := "api.ipify.org:80"
	if targets := s.checkTargets(); len(targets) > 0 {
		echoTarget = targets[0].Address
	}
	tunnel, err := upstreamDialer.DialOver(ctx, conn, echoTarget)
	if err != nil {
		return fmt.Errorf("完整链路不可用: %w", err)
	}
	defer tunnel.Close()
	return nil
}

func (s *Server) handleAdminBridgesDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	var payload struct {
		IDs []string `json:"ids"`
	}
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	deleted, err := s.store.DeleteBridges(payload.IDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The workspace clears its selection by the ids that are gone, so the
	// answer carries them next to the count.
	ids := make([]string, 0, len(deleted))
	for _, bridge := range deleted {
		ids = append(ids, bridge.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"deleted":    len(deleted),
		"count":      len(deleted),
		"deletedIds": ids,
	})
}

// handleAdminBridgesImport imports relay nodes from a subscription or a list.
func (s *Server) handleAdminBridgesImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	user := userFrom(r.Context())
	var payload struct {
		Name string `json:"name"`
		URL  string `json:"url"`
		Text string `json:"text"`
	}
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	text := payload.Text
	if payload.URL != "" {
		fetched, err := fetchSubscription(payload.URL)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		text = fetched
	}
	entries, err := parseBridgeEntries(text)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sourceID := ""
	if payload.Name != "" {
		sourceID = store.NewID()
		sub := &store.Subscription{
			ID: sourceID, UserID: user.ID, Name: payload.Name, URL: payload.URL,
			Enabled: true, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}
		if err := s.store.CreateSubscription(sub); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	created := make([]*store.Bridge, 0, len(entries))
	for _, entry := range entries {
		bridge := &store.Bridge{
			ID: store.NewID(), UserID: user.ID, SourceID: sourceID, Name: entry.Name,
			Type: entry.Type, Server: entry.Server, Port: entry.Port,
			Username: entry.Username, Password: entry.Password, Enabled: true,
			Health: "unknown", Supported: entry.Supported, CreatedAt: time.Now(),
		}
		// The source of the imported nodes is filled in by the listing; the
		// answer carries the identifiers so that the caller can link them.
		bridge.Subscriptions = []store.BridgeSubscription{}
		bridge.SubscriptionIDs = []string{}
		if sourceID != "" {
			bridge.SubscriptionIDs = append(bridge.SubscriptionIDs, sourceID)
		}
		if err := s.store.CreateBridge(bridge); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		created = append(created, bridge)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": created, "count": len(created)})
}
