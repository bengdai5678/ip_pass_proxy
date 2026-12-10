package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"unicornproxy/internal/auth"
	"unicornproxy/internal/store"
)

// sessionCookie is the name of the browser session cookie.
const sessionCookie = "up_session"

// handleSetup reports whether the workspace still needs its first administrator.
//
// A POST creates that first administrator. It is the same code path as the
// registration form, so the first account is created exactly like any other
// one — as an administrator, because nobody else exists yet.
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	users, err := s.store.ListUsers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if r.Method == http.MethodPost {
		if len(users) > 0 {
			writeError(w, http.StatusConflict, "工作台已完成初始化，请直接登录。")
			return
		}
		s.handleLogin(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"setupRequired":       len(users) == 0,
		"registrationEnabled": settings.RegistrationEnabled,
		"invitationRequired":  settings.InvitationRequired,
		"activationRequired":  settings.ActivationRequired,
	})
}

// loginRequest is the payload of the login and registration forms.
type loginRequest struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Password       string `json:"password"`
	InvitationCode string `json:"invitationCode"`
}

// handleLogin registers a new account or signs an existing one in.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	var payload loginRequest
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	payload.Email = strings.ToLower(strings.TrimSpace(payload.Email))
	payload.Name = strings.TrimSpace(payload.Name)

	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	users, err := s.store.ListUsers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	setupRequired := len(users) == 0

	existing, err := s.store.GetUserByEmail(payload.Email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var user *store.User
	if existing == nil {
		if !setupRequired && !settings.RegistrationEnabled {
			writeError(w, http.StatusForbidden, "注册暂未开放，请联系管理员。")
			return
		}
		if payload.Name == "" {
			writeError(w, http.StatusBadRequest, "请填写你的称呼。")
			return
		}
		if err := auth.ValidatePassword(payload.Password); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		// A fresh account needs an activation code when one is required.
		var invitation *store.Invitation
		if settings.InvitationRequired || setupRequired {
			if setupRequired {
				invitation = nil
			} else {
				invitation, err = s.store.GetInvitationByCode(strings.TrimSpace(payload.InvitationCode))
				if err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}
				if invitation == nil || !invitation.Enabled {
					writeError(w, http.StatusBadRequest, "激活码无效或已被停用。")
					return
				}
				if invitation.Used {
					writeError(w, http.StatusBadRequest, "该激活码已被使用。")
					return
				}
			}
		}

		hash, err := auth.HashPassword(payload.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		user = &store.User{
			ID:            store.NewID(),
			Name:          payload.Name,
			Email:         payload.Email,
			PasswordHash:  hash,
			Role:          "user",
			Enabled:       true,
			CreatedAt:     time.Now(),
			AccessEnabled: true,
			AccessState:   "active",
		}
		if setupRequired {
			user.Role = "admin"
			user.AccessPermanent = true
			now := time.Now()
			user.ActivatedAt = &now
		} else if invitation != nil {
			user.InvitationID = invitation.ID
			user.InvitationName = invitation.Name
			now := time.Now()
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
			writeError(w, http.StatusConflict, "该邮箱已被注册。")
			return
		}
	} else {
		if !auth.VerifyPassword(payload.Password, existing.PasswordHash) {
			writeError(w, http.StatusUnauthorized, "邮箱或密码不正确。")
			return
		}
		if !existing.Enabled {
			writeError(w, http.StatusForbidden, "账户已被停用。")
			return
		}
		user = existing
		// Renewing access with a fresh code.
		if !user.AccessPermanent && settings.InvitationRequired && payload.InvitationCode != "" {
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
		}
	}

	sessionID, err := auth.NewSessionID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := s.store.CreateSession(sessionID, user.ID, time.Now().Add(s.cfg.SessionTTL)); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(s.cfg.SessionTTL.Seconds()),
		Secure:   r.TLS != nil,
	})

	payloadUser, err := s.publicUser(user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": payloadUser})
}

// handleLogout ends the current session.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		_ = s.store.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// passwordRequest is the payload of the password change form.
type passwordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
	// Password is the field name the workspace form actually submits.
	Password string `json:"password"`
}

// handleChangePassword updates the signed-in account's password.
func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	user := userFrom(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "Please sign in to continue.")
		return
	}
	var payload passwordRequest
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	if !auth.VerifyPassword(payload.CurrentPassword, user.PasswordHash) {
		writeError(w, http.StatusBadRequest, "当前密码不正确。")
		return
	}
	newPassword := payload.NewPassword
	if newPassword == "" {
		newPassword = payload.Password
	}
	if err := auth.ValidatePassword(newPassword); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := s.store.UpdateUserPassword(user.ID, hash); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	payloadUser, err := s.publicUser(user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": payloadUser})
}

// handleMe returns the signed-in account together with workspace flags.
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	payloadUser, err := s.publicUser(user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":                payloadUser,
		"registrationEnabled": settings.RegistrationEnabled,
		"invitationRequired":  settings.InvitationRequired,
		"activationRequired":  settings.ActivationRequired,
	})
}

// activateWithCode adds the time an activation code grants to an account.
//
// The code is spent here, so it can only be used once. A permanent code turns
// the account into a permanently valid one; a timed code extends the current
// expiry, or starts a new period when the account has already expired.
func (s *Server) activateWithCode(user *store.User, rawCode string) error {
	invitation, err := s.store.GetInvitationByCode(strings.TrimSpace(rawCode))
	if err != nil {
		return err
	}
	if invitation == nil || !invitation.Enabled || invitation.Used {
		return errors.New("激活码无效或已被使用。")
	}
	now := time.Now()
	if invitation.Permanent {
		user.AccessPermanent = true
		user.AccessExpiresAt = nil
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
		return err
	}
	return s.store.UpdateUser(user)
}

// handleSelfActivate lets a signed-in account add time with an activation
// code. It is the self-service counterpart of the administrator endpoint.
func (s *Server) handleSelfActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}
	user := userFrom(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "Please sign in to continue.")
		return
	}
	var payload struct {
		InvitationCode string `json:"invitationCode"`
	}
	if err := decodeBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式无效。")
		return
	}
	if err := s.activateWithCode(user, payload.InvitationCode); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	payloadUser, err := s.publicUser(user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": payloadUser})
}

// publicUser converts a stored account into its API representation.
func (s *Server) publicUser(user *store.User) (map[string]any, error) {
	proxies, err := s.store.ListProxies(user.ID, false)
	if err != nil {
		return nil, err
	}
	remaining := int64(0)
	if !user.AccessPermanent && user.AccessExpiresAt != nil {
		remaining = int64(time.Until(*user.AccessExpiresAt).Seconds())
		if remaining < 0 {
			remaining = 0
		}
	}
	state := user.AccessState
	if !user.AccessEnabled {
		state = "disabled"
	} else if !user.AccessPermanent && user.AccessExpiresAt != nil && time.Now().After(*user.AccessExpiresAt) {
		state = "expired"
	}
	invitationValid := true
	if user.InvitationID != "" {
		if invitation, err := s.store.GetInvitation(user.InvitationID); err == nil && invitation != nil {
			invitationValid = invitation.Enabled
		}
	}
	return map[string]any{
		"id":                 user.ID,
		"name":               user.Name,
		"email":              user.Email,
		"role":               user.Role,
		"enabled":            user.Enabled,
		"createdAt":          user.CreatedAt,
		"accessEnabled":      user.AccessEnabled,
		"trafficBytes":       user.TrafficBytes,
		"proxyCount":         len(proxies),
		"invitationId":       user.InvitationID,
		"invitationName":     user.InvitationName,
		"invitationValid":    invitationValid,
		"invitationRequired": user.Role != "admin",
		"accessState":        state,
		"accessExpiresAt":    user.AccessExpiresAt,
		"accessPermanent":    user.AccessPermanent,
		"activatedAt":        user.ActivatedAt,
		"remainingSeconds":   remaining,
		"disabledReason":     user.DisabledReason,
	}, nil
}
