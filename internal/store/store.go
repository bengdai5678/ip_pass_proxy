// Package store implements the SQLite persistence layer for Unicorn Proxy.
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"unicornproxy/internal/upstream"
)

// Store owns the database handle and all queries.
type Store struct {
	db *sql.DB
	mu sync.Mutex
}

// Open connects to the SQLite database and applies the schema.
func Open(path string) (*Store, error) {
	dsn := path + "?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite tolerates one writer; keeping the pool small avoids lock churn.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.Ping(); err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'user',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  traffic_bytes INTEGER NOT NULL DEFAULT 0,
  invitation_id TEXT,
  invitation_name TEXT,
  access_enabled INTEGER NOT NULL DEFAULT 1,
  access_state TEXT NOT NULL DEFAULT 'active',
  access_expires_at TEXT,
  access_permanent INTEGER NOT NULL DEFAULT 0,
  activated_at TEXT,
  disabled_reason TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS proxies (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  name TEXT NOT NULL,
  type TEXT NOT NULL DEFAULT 'http',
  server TEXT NOT NULL,
  port INTEGER NOT NULL,
  username TEXT NOT NULL DEFAULT '',
  password TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  local_port INTEGER,
  endpoint_username TEXT NOT NULL,
  endpoint_password TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  last_error TEXT NOT NULL DEFAULT '',
  last_checked_at TEXT,
  latency_ms INTEGER NOT NULL DEFAULT 0,
  exit_ip TEXT NOT NULL DEFAULT '',
  traffic_bytes INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  endpoint_mode TEXT NOT NULL DEFAULT 'shared',
  port_allocated_at TEXT,
  port_last_used_at TEXT,
  port_released_at TEXT,
  port_error TEXT NOT NULL DEFAULT '',
  fixed_port INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_proxies_user ON proxies(user_id);

CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);

CREATE TABLE IF NOT EXISTS invitations (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  code TEXT NOT NULL UNIQUE,
  enabled INTEGER NOT NULL DEFAULT 1,
  duration_seconds INTEGER NOT NULL DEFAULT 0,
  permanent INTEGER NOT NULL DEFAULT 0,
  used INTEGER NOT NULL DEFAULT 0,
  used_by TEXT,
  used_at TEXT,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS bridges (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  source_id TEXT,
  name TEXT NOT NULL,
  type TEXT NOT NULL DEFAULT 'socks5',
  server TEXT NOT NULL,
  port INTEGER NOT NULL,
  username TEXT NOT NULL DEFAULT '',
  password TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  health TEXT NOT NULL DEFAULT 'unknown',
  latency_ms INTEGER NOT NULL DEFAULT 0,
  exit_ip TEXT NOT NULL DEFAULT '',
  last_checked_at TEXT,
  last_error TEXT NOT NULL DEFAULT '',
  supported INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS server_nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  ipv4 TEXT NOT NULL DEFAULT '',
  ipv6 TEXT NOT NULL DEFAULT '',
  hostname TEXT NOT NULL DEFAULT '',
  port INTEGER NOT NULL DEFAULT 0,
  listen_host TEXT NOT NULL DEFAULT '',
  endpoint_username TEXT NOT NULL DEFAULT '',
  endpoint_password TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  running INTEGER NOT NULL DEFAULT 0,
  subscription_path TEXT NOT NULL DEFAULT '',
  family TEXT NOT NULL DEFAULT 'ipv4',
  ss_enabled INTEGER NOT NULL DEFAULT 0,
  ss_port INTEGER NOT NULL DEFAULT 0,
  ss_method TEXT NOT NULL DEFAULT '',
  ss_password TEXT NOT NULL DEFAULT '',
  ss_udp INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  last_seen_at TEXT
);

CREATE TABLE IF NOT EXISTS subscriptions (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  name TEXT NOT NULL,
  url TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS port_pool (
  port INTEGER PRIMARY KEY,
  proxy_id TEXT,
  user_id TEXT,
  allocated_at TEXT,
  last_used_at TEXT,
  released_at TEXT,
  fixed INTEGER NOT NULL DEFAULT 0
);
`

func (s *Store) migrate() error {
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	// Older databases predate the server-node columns that the workspace
	// form sends, so they are added on top of the existing table.
	for _, column := range []struct{ name, definition string }{
		{"listen_host", "TEXT NOT NULL DEFAULT ''"},
		{"endpoint_password", "TEXT NOT NULL DEFAULT ''"},
		{"ss_enabled", "INTEGER NOT NULL DEFAULT 0"},
		{"ss_port", "INTEGER NOT NULL DEFAULT 0"},
		{"ss_method", "TEXT NOT NULL DEFAULT ''"},
		{"ss_password", "TEXT NOT NULL DEFAULT ''"},
		{"ss_udp", "INTEGER NOT NULL DEFAULT 0"},
		{"status", "TEXT NOT NULL DEFAULT ''"},
		{"last_error", "TEXT NOT NULL DEFAULT ''"},
		{"port_error", "TEXT NOT NULL DEFAULT ''"},
		{"active_connections", "INTEGER NOT NULL DEFAULT 0"},
	} {
		if _, err := s.db.Exec(`ALTER TABLE server_nodes ADD COLUMN ` + column.name + ` ` + column.definition); err != nil &&
			!strings.Contains(err.Error(), "duplicate column") {
			return err
		}
	}
	// A relay node of a protocol the forwarder cannot speak is kept in the
	// list, but it is marked as unsupported.
	if _, err := s.db.Exec(`ALTER TABLE bridges ADD COLUMN supported INTEGER NOT NULL DEFAULT 1`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column") {
		return err
	}
	return nil
}

// ---------------------------------------------------------------- helpers

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func parseTS(v sql.NullString) *time.Time {
	if !v.Valid || v.String == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, v.String)
	if err != nil {
		return nil
	}
	return &t
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func strPtr(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

// tsPtr renders an optional timestamp for storage.
func tsPtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return ts(*t)
}

func errIsNoRows(err error) bool { return err == sql.ErrNoRows }

// ---------------------------------------------------------------- settings

// GetSettings reads the global settings, applying defaults for missing keys.
func (s *Store) GetSettings() (Settings, error) {
	rows, err := s.db.Query("SELECT key, value FROM settings")
	if err != nil {
		return Settings{}, err
	}
	defer rows.Close()
	values := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return Settings{}, err
		}
		values[k] = v
	}
	settings := Settings{
		PublicHost:                 values["publicHost"],
		SharedPort:                 atoiDefault(values["sharedPort"], 18792),
		SharedPortConfigured:       values["sharedPortConfigured"] == "true",
		ProxyListenHost:            values["proxyListenHost"],
		DefaultBridgeID:            values["defaultBridgeId"],
		RelayMode:                  orDefault(values["relayMode"], "manual"),
		RelayCandidateIDs:          splitList(values["relayCandidateIds"]),
		IndividualPortIdleMinutes:  atoiDefault(values["individualPortIdleMinutes"], 60),
		IndividualPortLimitPerUser: atoiDefault(values["individualPortLimitPerUser"], 200),
		IndividualPortTotalLimit:   atoiDefault(values["individualPortTotalLimit"], 2000),
		IndividualPortExcludedList: values["individualPortExcludedRanges"],
		RegistrationEnabled:        values["registrationEnabled"] != "false",
		RegistrationConfigured:     values["registrationEnabled"] != "",
		InvitationRequired:         values["invitationRequired"] != "false",
		ActivationRequired:         values["activationRequired"] != "false",
		CoreEnabled:                values["coreEnabled"] == "true",
		CorePort:                   atoiDefault(values["corePort"], 0),
		RelayCheckIntervalSec:      atoiDefault(values["relayCheckIntervalSec"], 300),
		RelaySwitchThresholdPct:    atoiDefault(values["relaySwitchThresholdPercent"], 20),
		RelayFailureThreshold:      atoiDefault(values["relayFailureThreshold"], 2),
		RelayMinHoldSec:            atoiDefault(values["relayMinHoldSec"], 120),
		CheckURL:                   orDefault(values["checkUrl"], upstream.DefaultCheckURL),
		CorePath:                   values["corePath"],
	}
	return settings, nil
}

// SaveSettings persists the mutable subset of the global settings.
func (s *Store) SaveSettings(settings Settings) error {
	pairs := map[string]string{
		"publicHost":                   settings.PublicHost,
		"sharedPort":                   fmt.Sprint(settings.SharedPort),
		"sharedPortConfigured":         fmt.Sprint(settings.SharedPortConfigured),
		"proxyListenHost":              settings.ProxyListenHost,
		"defaultBridgeId":              settings.DefaultBridgeID,
		"relayMode":                    settings.RelayMode,
		"relayCandidateIds":            strings.Join(settings.RelayCandidateIDs, ","),
		"individualPortIdleMinutes":    fmt.Sprint(settings.IndividualPortIdleMinutes),
		"individualPortLimitPerUser":   fmt.Sprint(settings.IndividualPortLimitPerUser),
		"individualPortTotalLimit":     fmt.Sprint(settings.IndividualPortTotalLimit),
		"individualPortExcludedRanges": settings.IndividualPortExcludedList,
		"registrationEnabled":          fmt.Sprint(settings.RegistrationEnabled),
		"invitationRequired":           fmt.Sprint(settings.InvitationRequired),
		"activationRequired":           fmt.Sprint(settings.ActivationRequired),
		"coreEnabled":                  fmt.Sprint(settings.CoreEnabled),
		"corePort":                     fmt.Sprint(settings.CorePort),
		"relayCheckIntervalSec":        fmt.Sprint(settings.RelayCheckIntervalSec),
		"relaySwitchThresholdPercent":  fmt.Sprint(settings.RelaySwitchThresholdPct),
		"relayFailureThreshold":        fmt.Sprint(settings.RelayFailureThreshold),
		"relayMinHoldSec":              fmt.Sprint(settings.RelayMinHoldSec),
		"checkUrl":                     settings.CheckURL,
		"corePath":                     settings.CorePath,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range pairs {
		if _, err := s.db.Exec("INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", k, v); err != nil {
			return err
		}
	}
	return nil
}

func atoiDefault(v string, fallback int) int {
	if v == "" {
		return fallback
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
		return fallback
	}
	return n
}

func orDefault(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

// splitList parses a comma-separated value into a slice, never returning nil.
func splitList(v string) []string {
	out := make([]string, 0)
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// ---------------------------------------------------------------- users

const userColumns = `id,name,email,password_hash,role,enabled,created_at,traffic_bytes,
	invitation_id,invitation_name,access_enabled,access_state,access_expires_at,
	access_permanent,activated_at,disabled_reason`

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	var created string
	var expires, activated sql.NullString
	var invID, invName sql.NullString
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Enabled, &created,
		&u.TrafficBytes, &invID, &invName, &u.AccessEnabled, &u.AccessState, &expires,
		&u.AccessPermanent, &activated, &u.DisabledReason)
	if err != nil {
		return nil, err
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	u.InvitationID = invID.String
	u.InvitationName = invName.String
	u.AccessExpiresAt = parseTS(expires)
	u.ActivatedAt = parseTS(activated)
	return &u, nil
}

// CreateUser inserts a new account.
func (s *Store) CreateUser(u *User) error {
	_, err := s.db.Exec(`INSERT INTO users(id,name,email,password_hash,role,enabled,created_at,
		traffic_bytes,invitation_id,invitation_name,access_enabled,access_state,access_expires_at,
		access_permanent,activated_at,disabled_reason)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, u.Name, u.Email, u.PasswordHash, u.Role, boolInt(u.Enabled), ts(u.CreatedAt),
		u.TrafficBytes, strPtr(&u.InvitationID), strPtr(&u.InvitationName),
		boolInt(u.AccessEnabled), u.AccessState, tsPtr(u.AccessExpiresAt),
		boolInt(u.AccessPermanent), tsPtr(u.ActivatedAt), u.DisabledReason)
	return err
}

// GetUserByEmail looks up an account by its unique email address.
func (s *Store) GetUserByEmail(email string) (*User, error) {
	row := s.db.QueryRow(`SELECT `+userColumns+` FROM users WHERE email=?`, strings.ToLower(email))
	u, err := scanUser(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return u, err
}

// GetUserByID looks up an account by identifier.
func (s *Store) GetUserByID(id string) (*User, error) {
	row := s.db.QueryRow(`SELECT `+userColumns+` FROM users WHERE id=?`, id)
	u, err := scanUser(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return u, err
}

// ListUsers returns all accounts ordered by creation time.
func (s *Store) ListUsers() ([]*User, error) {
	rows, err := s.db.Query(`SELECT ` + userColumns + ` FROM users ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// UpdateUser writes the mutable account fields.
func (s *Store) UpdateUser(u *User) error {
	_, err := s.db.Exec(`UPDATE users SET name=?,role=?,enabled=?,traffic_bytes=?,invitation_id=?,
		invitation_name=?,access_enabled=?,access_state=?,access_expires_at=?,access_permanent=?,
		activated_at=?,disabled_reason=? WHERE id=?`,
		u.Name, u.Role, boolInt(u.Enabled), u.TrafficBytes, strPtr(&u.InvitationID),
		strPtr(&u.InvitationName), boolInt(u.AccessEnabled), u.AccessState,
		tsPtr(u.AccessExpiresAt), boolInt(u.AccessPermanent), tsPtr(u.ActivatedAt),
		u.DisabledReason, u.ID)
	return err
}

// UpdateUserPassword replaces the stored password hash.
func (s *Store) UpdateUserPassword(id, hash string) error {
	_, err := s.db.Exec("UPDATE users SET password_hash=? WHERE id=?", hash, id)
	return err
}

// DeleteUser removes an account.
func (s *Store) DeleteUser(id string) error {
	_, err := s.db.Exec("DELETE FROM users WHERE id=?", id)
	return err
}

// AddUserTraffic accumulates transferred bytes for an account.
func (s *Store) AddUserTraffic(id string, delta int64) {
	_, _ = s.db.Exec("UPDATE users SET traffic_bytes = traffic_bytes + ? WHERE id=?", delta, id)
}

// ---------------------------------------------------------------- sessions

// CreateSession stores a browser session.
func (s *Store) CreateSession(id, userID string, expires time.Time) error {
	_, err := s.db.Exec("INSERT INTO sessions(id,user_id,expires_at,created_at) VALUES(?,?,?,?)",
		id, userID, ts(expires), ts(time.Now()))
	return err
}

// GetSessionUser resolves a session cookie to its account.
func (s *Store) GetSessionUser(sessionID string) (*User, error) {
	var userID, expires string
	err := s.db.QueryRow("SELECT user_id,expires_at FROM sessions WHERE id=?", sessionID).Scan(&userID, &expires)
	if errIsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	exp, perr := time.Parse(time.RFC3339Nano, expires)
	if perr != nil || time.Now().After(exp) {
		_, _ = s.db.Exec("DELETE FROM sessions WHERE id=?", sessionID)
		return nil, nil
	}
	return s.GetUserByID(userID)
}

// DeleteSession removes a session.
func (s *Store) DeleteSession(id string) error {
	_, err := s.db.Exec("DELETE FROM sessions WHERE id=?", id)
	return err
}

// ---------------------------------------------------------------- proxies

const proxyColumns = `id,user_id,name,type,server,port,username,password,enabled,local_port,
	endpoint_username,endpoint_password,status,last_error,last_checked_at,latency_ms,exit_ip,
	traffic_bytes,created_at,endpoint_mode,port_allocated_at,port_last_used_at,port_released_at,
	port_error,fixed_port`

func scanProxy(row interface{ Scan(...any) error }) (*Proxy, error) {
	var p Proxy
	var created string
	var localPort sql.NullInt64
	var checked, allocated, lastUsed, released sql.NullString
	err := row.Scan(&p.ID, &p.UserID, &p.Name, &p.Type, &p.Server, &p.Port, &p.Username, &p.Password,
		&p.Enabled, &localPort, &p.EndpointUsername, &p.EndpointPassword, &p.Status, &p.LastError,
		&checked, &p.LatencyMs, &p.ExitIP, &p.TrafficBytes, &created, &p.EndpointMode,
		&allocated, &lastUsed, &released, &p.PortError, &p.FixedPort)
	if err != nil {
		return nil, err
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	if localPort.Valid {
		v := int(localPort.Int64)
		p.LocalPort = &v
	}
	p.LastCheckedAt = parseTS(checked)
	p.PortAllocatedAt = parseTS(allocated)
	p.PortLastUsedAt = parseTS(lastUsed)
	p.PortReleasedAt = parseTS(released)
	return &p, nil
}

// CreateProxy inserts a proxy record.
func (s *Store) CreateProxy(p *Proxy) error {
	_, err := s.db.Exec(`INSERT INTO proxies(`+proxyColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.ID, p.UserID, p.Name, p.Type, p.Server, p.Port, p.Username, p.Password,
		boolInt(p.Enabled), p.LocalPort, p.EndpointUsername, p.EndpointPassword, p.Status, p.LastError,
		tsPtr(p.LastCheckedAt), p.LatencyMs, p.ExitIP, p.TrafficBytes, ts(p.CreatedAt), p.EndpointMode,
		tsPtr(p.PortAllocatedAt), tsPtr(p.PortLastUsedAt), tsPtr(p.PortReleasedAt), p.PortError,
		boolInt(p.FixedPort))
	return err
}

// UpdateProxy writes the mutable proxy fields.
//
// This is a whole-row save: it overwrites every column it lists, including
// the ones that other parts of the workspace own — the health check writes
// the status columns, the port pool writes the port columns. It is therefore
// only safe when nothing else writes the same row at the same time; for a
// local change use one of the partial updates below.
func (s *Store) UpdateProxy(p *Proxy) error {
	_, err := s.db.Exec(`UPDATE proxies SET name=?,type=?,server=?,port=?,username=?,password=?,
		enabled=?,local_port=?,status=?,last_error=?,last_checked_at=?,latency_ms=?,exit_ip=?,
		traffic_bytes=?,endpoint_mode=?,port_allocated_at=?,port_last_used_at=?,port_released_at=?,
		port_error=?,fixed_port=? WHERE id=?`,
		p.Name, p.Type, p.Server, p.Port, p.Username, p.Password, boolInt(p.Enabled), p.LocalPort,
		p.Status, p.LastError, tsPtr(p.LastCheckedAt), p.LatencyMs, p.ExitIP, p.TrafficBytes,
		p.EndpointMode, tsPtr(p.PortAllocatedAt), tsPtr(p.PortLastUsedAt), tsPtr(p.PortReleasedAt),
		p.PortError, boolInt(p.FixedPort), p.ID)
	return err
}

// UpdateProxyCheck writes only the columns that a health check produces.
//
// The check runs in the background and must never write back a snapshot it
// took before the user changed the record: a stale snapshot would undo a
// stop, drop an allocated port or revive an old protocol. The partial update
// touches the check columns alone; the protocol is written only when the
// probe actually detected one.
func (s *Store) UpdateProxyCheck(id string, status string, lastError string, latencyMs int,
	exitIP string, lastCheckedAt *time.Time, kind string) error {
	if kind == "" {
		_, err := s.db.Exec(`UPDATE proxies SET status=?,last_error=?,latency_ms=?,exit_ip=?,
			last_checked_at=? WHERE id=?`,
			status, lastError, latencyMs, exitIP, tsPtr(lastCheckedAt), id)
		return err
	}
	_, err := s.db.Exec(`UPDATE proxies SET status=?,last_error=?,latency_ms=?,exit_ip=?,
		last_checked_at=?,type=? WHERE id=?`,
		status, lastError, latencyMs, exitIP, tsPtr(lastCheckedAt), kind, id)
	return err
}

// UpdateProxyEnabled writes only the enabled flag.
//
// Stopping a proxy must not be undone by a concurrent check or port
// operation, so the flag is written on its own.
func (s *Store) UpdateProxyEnabled(id string, enabled bool) error {
	_, err := s.db.Exec("UPDATE proxies SET enabled=? WHERE id=?", boolInt(enabled), id)
	return err
}

// UpdateProxyPort writes only the port columns.
//
// These columns belong to the port pool: an allocation, a renewal, a release
// and the idle reclaim all write them, and the health check must not carry
// them back in a snapshot. A nil localPort clears the port of the proxy.
func (s *Store) UpdateProxyPort(id string, localPort *int, endpointMode string,
	allocatedAt, lastUsedAt, releasedAt *time.Time, portError string, fixedPort bool) error {
	_, err := s.db.Exec(`UPDATE proxies SET local_port=?,endpoint_mode=?,port_allocated_at=?,
		port_last_used_at=?,port_released_at=?,port_error=?,fixed_port=? WHERE id=?`,
		localPort, endpointMode, tsPtr(allocatedAt), tsPtr(lastUsedAt), tsPtr(releasedAt),
		portError, boolInt(fixedPort), id)
	return err
}

// UpdateProxyTraffic writes only the transferred byte counter.
//
// The counter grows while the proxy serves traffic, so it must not be
// written back from a snapshot that was taken earlier.
func (s *Store) UpdateProxyTraffic(id string, trafficBytes int64) error {
	_, err := s.db.Exec("UPDATE proxies SET traffic_bytes=? WHERE id=?", trafficBytes, id)
	return err
}

// UpdateProxyDetails writes only the fields the user may edit by hand.
//
// The protocol is written when the caller supplies one; a nil protocol
// leaves the stored protocol alone, so that a partial update does not erase
// a protocol the user picked.
func (s *Store) UpdateProxyDetails(id string, name string, server string, port int,
	username string, password string, kind *string) error {
	if kind == nil {
		_, err := s.db.Exec(`UPDATE proxies SET name=?,server=?,port=?,username=?,password=?
			WHERE id=?`, name, server, port, username, password, id)
		return err
	}
	_, err := s.db.Exec(`UPDATE proxies SET name=?,server=?,port=?,username=?,password=?,type=?
		WHERE id=?`, name, server, port, username, password, *kind, id)
	return err
}

// DeleteProxy removes a proxy record.
func (s *Store) DeleteProxy(id string) error {
	_, err := s.db.Exec("DELETE FROM proxies WHERE id=?", id)
	return err
}

// DeleteProxies removes several proxy records and returns the affected rows.
func (s *Store) DeleteProxies(ids []string) ([]*Proxy, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT `+proxyColumns+` FROM proxies WHERE id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Proxy, 0)
	for rows.Next() {
		p, err := scanProxy(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if _, err := s.db.Exec(`DELETE FROM proxies WHERE id IN (`+placeholders+`)`, args...); err != nil {
		return nil, err
	}
	return out, nil
}

// ListProxies returns the proxies visible to a user; admins may request all.
func (s *Store) ListProxies(userID string, all bool) ([]*Proxy, error) {
	query := `SELECT ` + proxyColumns + ` FROM proxies`
	args := []any{}
	if !all {
		query += ` WHERE user_id=?`
		args = append(args, userID)
	}
	query += ` ORDER BY created_at ASC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Proxy, 0)
	for rows.Next() {
		p, err := scanProxy(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetProxy loads a single proxy record.
func (s *Store) GetProxy(id string) (*Proxy, error) {
	row := s.db.QueryRow(`SELECT `+proxyColumns+` FROM proxies WHERE id=?`, id)
	p, err := scanProxy(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return p, err
}

// GetProxyByEndpointUsername resolves the routing key to its proxy.
func (s *Store) GetProxyByEndpointUsername(name string) (*Proxy, error) {
	row := s.db.QueryRow(`SELECT `+proxyColumns+` FROM proxies WHERE endpoint_username=?`, name)
	p, err := scanProxy(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return p, err
}

// RotateEndpointCredentials issues fresh endpoint credentials for a proxy.
func (s *Store) RotateEndpointCredentials(id, username, password string) error {
	_, err := s.db.Exec("UPDATE proxies SET endpoint_username=?,endpoint_password=? WHERE id=?", username, password, id)
	return err
}

// AddProxyTraffic accumulates transferred bytes for a proxy.
func (s *Store) AddProxyTraffic(id string, delta int64) {
	_, _ = s.db.Exec("UPDATE proxies SET traffic_bytes = traffic_bytes + ? WHERE id=?", delta, id)
}

// ---------------------------------------------------------------- invitations

const invitationColumns = `id,name,code,enabled,duration_seconds,permanent,used,used_by,used_at,created_at`

func scanInvitation(row interface{ Scan(...any) error }) (*Invitation, error) {
	var i Invitation
	var created string
	var usedBy, usedAt sql.NullString
	err := row.Scan(&i.ID, &i.Name, &i.Code, &i.Enabled, &i.Duration, &i.Permanent, &i.Used, &usedBy, &usedAt, &created)
	if err != nil {
		return nil, err
	}
	i.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	i.UsedBy = usedBy.String
	i.UsedAt = parseTS(usedAt)
	return &i, nil
}

// CreateInvitation stores an activation code.
func (s *Store) CreateInvitation(i *Invitation) error {
	_, err := s.db.Exec(`INSERT INTO invitations(`+invitationColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		i.ID, i.Name, i.Code, boolInt(i.Enabled), i.Duration, boolInt(i.Permanent),
		boolInt(i.Used), strPtr(&i.UsedBy), tsPtr(i.UsedAt), ts(i.CreatedAt))
	return err
}

// ListInvitations returns every activation code.
func (s *Store) ListInvitations() ([]*Invitation, error) {
	rows, err := s.db.Query(`SELECT ` + invitationColumns + ` FROM invitations ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Invitation, 0)
	for rows.Next() {
		i, err := scanInvitation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// GetInvitationByCode looks up an activation code by its value.
func (s *Store) GetInvitationByCode(code string) (*Invitation, error) {
	row := s.db.QueryRow(`SELECT `+invitationColumns+` FROM invitations WHERE code=?`, code)
	i, err := scanInvitation(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return i, err
}

// GetInvitation loads an activation code by identifier.
func (s *Store) GetInvitation(id string) (*Invitation, error) {
	row := s.db.QueryRow(`SELECT `+invitationColumns+` FROM invitations WHERE id=?`, id)
	i, err := scanInvitation(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return i, err
}

// UpdateInvitation writes the mutable activation code fields.
func (s *Store) UpdateInvitation(i *Invitation) error {
	_, err := s.db.Exec("UPDATE invitations SET name=?,enabled=?,duration_seconds=?,permanent=?,used=?,used_by=?,used_at=? WHERE id=?",
		i.Name, boolInt(i.Enabled), i.Duration, boolInt(i.Permanent), boolInt(i.Used),
		strPtr(&i.UsedBy), tsPtr(i.UsedAt), i.ID)
	return err
}

// DeleteInvitation removes an activation code.
func (s *Store) DeleteInvitation(id string) error {
	_, err := s.db.Exec("DELETE FROM invitations WHERE id=?", id)
	return err
}

// ---------------------------------------------------------------- bridges

const bridgeColumns = `id,user_id,source_id,name,type,server,port,username,password,enabled,health,
	latency_ms,exit_ip,last_checked_at,last_error,supported,created_at`

func scanBridge(row interface{ Scan(...any) error }) (*Bridge, error) {
	var b Bridge
	var created string
	var source sql.NullString
	var checked sql.NullString
	err := row.Scan(&b.ID, &b.UserID, &source, &b.Name, &b.Type, &b.Server, &b.Port, &b.Username,
		&b.Password, &b.Enabled, &b.Health, &b.LatencyMs, &b.ExitIP, &checked, &b.LastError,
		&b.Supported, &created)
	if err != nil {
		return nil, err
	}
	b.SourceID = source.String
	b.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	b.LastCheckedAt = parseTS(checked)
	return &b, nil
}

// CreateBridge inserts a relay node.
func (s *Store) CreateBridge(b *Bridge) error {
	_, err := s.db.Exec(`INSERT INTO bridges(`+bridgeColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		b.ID, b.UserID, strPtr(&b.SourceID), b.Name, b.Type, b.Server, b.Port, b.Username, b.Password,
		boolInt(b.Enabled), b.Health, b.LatencyMs, b.ExitIP, tsPtr(b.LastCheckedAt), b.LastError,
		boolInt(b.Supported), ts(b.CreatedAt))
	return err
}

// ListBridges returns the relay nodes visible to a user.
func (s *Store) ListBridges(userID string, all bool) ([]*Bridge, error) {
	query := `SELECT ` + bridgeColumns + ` FROM bridges`
	args := []any{}
	if !all {
		query += ` WHERE user_id=?`
		args = append(args, userID)
	}
	query += ` ORDER BY created_at ASC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Bridge, 0)
	for rows.Next() {
		b, err := scanBridge(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// GetBridge loads a relay node by identifier.
func (s *Store) GetBridge(id string) (*Bridge, error) {
	row := s.db.QueryRow(`SELECT `+bridgeColumns+` FROM bridges WHERE id=?`, id)
	b, err := scanBridge(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return b, err
}

// UpdateBridge writes the mutable relay node fields.
func (s *Store) UpdateBridge(b *Bridge) error {
	_, err := s.db.Exec(`UPDATE bridges SET name=?,type=?,server=?,port=?,username=?,password=?,
		enabled=?,health=?,latency_ms=?,exit_ip=?,last_checked_at=?,last_error=?,supported=? WHERE id=?`,
		b.Name, b.Type, b.Server, b.Port, b.Username, b.Password, boolInt(b.Enabled), b.Health,
		b.LatencyMs, b.ExitIP, tsPtr(b.LastCheckedAt), b.LastError, boolInt(b.Supported), b.ID)
	return err
}

// DeleteBridge removes a relay node.
func (s *Store) DeleteBridge(id string) error {
	_, err := s.db.Exec("DELETE FROM bridges WHERE id=?", id)
	return err
}

// DeleteBridges removes several relay nodes and returns the affected rows.
func (s *Store) DeleteBridges(ids []string) ([]*Bridge, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT `+bridgeColumns+` FROM bridges WHERE id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Bridge, 0)
	for rows.Next() {
		b, err := scanBridge(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if _, err := s.db.Exec(`DELETE FROM bridges WHERE id IN (`+placeholders+`)`, args...); err != nil {
		return nil, err
	}
	return out, nil
}

// ---------------------------------------------------------------- server nodes

const serverNodeColumns = `id,name,ipv4,ipv6,hostname,port,listen_host,endpoint_username,endpoint_password,enabled,running,
	subscription_path,family,ss_enabled,ss_port,ss_method,ss_password,ss_udp,status,last_error,port_error,
	active_connections,created_at,last_seen_at`

func scanServerNode(row interface{ Scan(...any) error }) (*ServerNode, error) {
	var n ServerNode
	var created string
	var seen sql.NullString
	err := row.Scan(&n.ID, &n.Name, &n.IPv4, &n.IPv6, &n.Hostname, &n.Port, &n.ListenHost,
		&n.EndpointUsername, &n.EndpointPassword, &n.Enabled, &n.Running, &n.SubscriptionPath, &n.Family,
		&n.SSEnabled, &n.SSPort, &n.SSMethod, &n.SSPassword, &n.SSUDP,
		&n.Status, &n.LastError, &n.PortError, &n.ActiveConnections, &created, &seen)
	if err != nil {
		return nil, err
	}
	n.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	n.LastSeenAt = parseTS(seen)
	return &n, nil
}

// CreateServerNode inserts a backend node.
func (s *Store) CreateServerNode(n *ServerNode) error {
	_, err := s.db.Exec(`INSERT INTO server_nodes(`+serverNodeColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		n.ID, n.Name, n.IPv4, n.IPv6, n.Hostname, n.Port, n.ListenHost, n.EndpointUsername,
		n.EndpointPassword, boolInt(n.Enabled), boolInt(n.Running), n.SubscriptionPath, n.Family,
		boolInt(n.SSEnabled), n.SSPort, n.SSMethod, n.SSPassword, boolInt(n.SSUDP),
		n.Status, n.LastError, n.PortError, n.ActiveConnections,
		ts(n.CreatedAt), tsPtr(n.LastSeenAt))
	return err
}

// ListServerNodes returns every registered backend node.
func (s *Store) ListServerNodes() ([]*ServerNode, error) {
	rows, err := s.db.Query(`SELECT ` + serverNodeColumns + ` FROM server_nodes ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*ServerNode, 0)
	for rows.Next() {
		n, err := scanServerNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// GetServerNode loads a backend node by identifier.
func (s *Store) GetServerNode(id string) (*ServerNode, error) {
	row := s.db.QueryRow(`SELECT `+serverNodeColumns+` FROM server_nodes WHERE id=?`, id)
	n, err := scanServerNode(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return n, err
}

// UpdateServerNode writes the mutable backend node fields.
func (s *Store) UpdateServerNode(n *ServerNode) error {
	_, err := s.db.Exec(`UPDATE server_nodes SET name=?,ipv4=?,ipv6=?,hostname=?,port=?,
		listen_host=?,endpoint_username=?,endpoint_password=?,enabled=?,running=?,subscription_path=?,family=?,
		ss_enabled=?,ss_port=?,ss_method=?,ss_password=?,ss_udp=?,status=?,last_error=?,port_error=?,
		active_connections=?,last_seen_at=? WHERE id=?`,
		n.Name, n.IPv4, n.IPv6, n.Hostname, n.Port, n.ListenHost, n.EndpointUsername, n.EndpointPassword,
		boolInt(n.Enabled), boolInt(n.Running), n.SubscriptionPath, n.Family,
		boolInt(n.SSEnabled), n.SSPort, n.SSMethod, n.SSPassword, boolInt(n.SSUDP),
		n.Status, n.LastError, n.PortError, n.ActiveConnections,
		tsPtr(n.LastSeenAt), n.ID)
	return err
}

// DeleteServerNode removes a backend node.
func (s *Store) DeleteServerNode(id string) error {
	_, err := s.db.Exec("DELETE FROM server_nodes WHERE id=?", id)
	return err
}

// ---------------------------------------------------------------- subscriptions

const subscriptionColumns = `id,user_id,name,url,enabled,created_at,updated_at`

func scanSubscription(row interface{ Scan(...any) error }) (*Subscription, error) {
	var sub Subscription
	var created, updated string
	err := row.Scan(&sub.ID, &sub.UserID, &sub.Name, &sub.URL, &sub.Enabled, &created, &updated)
	if err != nil {
		return nil, err
	}
	sub.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	sub.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	return &sub, nil
}

// CreateSubscription inserts a subscription source.
func (s *Store) CreateSubscription(sub *Subscription) error {
	_, err := s.db.Exec(`INSERT INTO subscriptions(`+subscriptionColumns+`) VALUES(?,?,?,?,?,?,?)`,
		sub.ID, sub.UserID, sub.Name, sub.URL, boolInt(sub.Enabled), ts(sub.CreatedAt), ts(sub.UpdatedAt))
	return err
}

// ListSubscriptions returns the subscriptions visible to a user.
func (s *Store) ListSubscriptions(userID string, all bool) ([]*Subscription, error) {
	query := `SELECT ` + subscriptionColumns + ` FROM subscriptions`
	args := []any{}
	if !all {
		query += ` WHERE user_id=?`
		args = append(args, userID)
	}
	query += ` ORDER BY created_at ASC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Subscription, 0)
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

// GetSubscription loads a subscription by identifier.
func (s *Store) GetSubscription(id string) (*Subscription, error) {
	row := s.db.QueryRow(`SELECT `+subscriptionColumns+` FROM subscriptions WHERE id=?`, id)
	sub, err := scanSubscription(row)
	if errIsNoRows(err) {
		return nil, nil
	}
	return sub, err
}

// UpdateSubscription writes the mutable subscription fields.
func (s *Store) UpdateSubscription(sub *Subscription) error {
	_, err := s.db.Exec("UPDATE subscriptions SET name=?,url=?,enabled=?,updated_at=? WHERE id=?",
		sub.Name, sub.URL, boolInt(sub.Enabled), ts(sub.UpdatedAt), sub.ID)
	return err
}

// DeleteSubscription removes a subscription.
func (s *Store) DeleteSubscription(id string) error {
	_, err := s.db.Exec("DELETE FROM subscriptions WHERE id=?", id)
	return err
}

// DeleteSubscriptions removes several subscriptions and returns the affected rows.
func (s *Store) DeleteSubscriptions(ids []string) ([]*Subscription, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT `+subscriptionColumns+` FROM subscriptions WHERE id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Subscription, 0)
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if _, err := s.db.Exec(`DELETE FROM subscriptions WHERE id IN (`+placeholders+`)`, args...); err != nil {
		return nil, err
	}
	return out, nil
}

// ---------------------------------------------------------------- port pool

// PortEntry describes one port in the individual-port pool.
type PortEntry struct {
	Port        int        `json:"port"`
	ProxyID     string     `json:"proxyId"`
	UserID      string     `json:"userId"`
	AllocatedAt *time.Time `json:"allocatedAt"`
	LastUsedAt  *time.Time `json:"lastUsedAt"`
	ReleasedAt  *time.Time `json:"releasedAt"`
	Fixed       bool       `json:"fixed"`
}

// ClaimPort allocates a free port for a proxy, preferring one the proxy held
// before so that repeated exports keep the same entry.
func (s *Store) ClaimPort(proxyID, userID string, start, end int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var existing sql.NullInt64
	_ = s.db.QueryRow("SELECT local_port FROM proxies WHERE id=?", proxyID).Scan(&existing)
	if existing.Valid && existing.Int64 >= int64(start) && existing.Int64 <= int64(end) {
		port := int(existing.Int64)
		_, err := s.db.Exec(`INSERT INTO port_pool(port,proxy_id,user_id,allocated_at,last_used_at,released_at,fixed)
			VALUES(?,?,?,?,?,NULL,0)
			ON CONFLICT(port) DO UPDATE SET proxy_id=excluded.proxy_id, user_id=excluded.user_id,
			allocated_at=excluded.allocated_at, last_used_at=excluded.last_used_at, released_at=NULL, fixed=0`,
			port, proxyID, userID, ts(time.Now()), ts(time.Now()))
		return port, err
	}

	var busy int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM port_pool WHERE released_at IS NULL AND port BETWEEN ? AND ?", start, end).Scan(&busy)
	if busy >= end-start+1 {
		return 0, fmt.Errorf("独立端口池已满")
	}

	// Take the lowest free port so allocations stay predictable.
	for port := start; port <= end; port++ {
		free, err := s.portFree(port)
		if err != nil {
			return 0, err
		}
		if !free {
			continue
		}
		_, err = s.db.Exec(`INSERT INTO port_pool(port,proxy_id,user_id,allocated_at,last_used_at,released_at,fixed)
			VALUES(?,?,?,?,?,NULL,0)
			ON CONFLICT(port) DO UPDATE SET proxy_id=excluded.proxy_id, user_id=excluded.user_id,
			allocated_at=excluded.allocated_at, last_used_at=excluded.last_used_at, released_at=NULL, fixed=0`,
			port, proxyID, userID, ts(time.Now()), ts(time.Now()))
		if err != nil {
			return 0, err
		}
		return port, nil
	}
	return 0, fmt.Errorf("独立端口池已满")
}

// ClaimPortFor reserves a specific port for a proxy.
func (s *Store) ClaimPortFor(proxyID, userID string, port int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`INSERT INTO port_pool(port,proxy_id,user_id,allocated_at,last_used_at,released_at,fixed)
		VALUES(?,?,?,?,?,NULL,0)
		ON CONFLICT(port) DO UPDATE SET proxy_id=excluded.proxy_id, user_id=excluded.user_id,
		allocated_at=excluded.allocated_at, last_used_at=excluded.last_used_at, released_at=NULL, fixed=0`,
		port, proxyID, userID, ts(time.Now()), ts(time.Now()))
	return err
}

// ClaimPortForWithinQuota claims a port for a proxy, but only when the
// owner still has room.
//
// The count and the claim happen under one lock, so that concurrent requests
// cannot all observe the same free quota and each take a port. It returns
// the number of ports the owner holds after the claim.
func (s *Store) ClaimPortForWithinQuota(proxyID, userID string, port int, limit int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var used int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM port_pool WHERE user_id=? AND released_at IS NULL`, userID).Scan(&used)
	if err != nil {
		return used, err
	}
	// The port that is claimed for this proxy does not count twice.
	if used >= limit {
		return used, fmt.Errorf("独立端口数量已达上限（%d 个）。", limit)
	}
	_, err = s.db.Exec(`INSERT INTO port_pool(port,proxy_id,user_id,allocated_at,last_used_at,released_at,fixed)
		VALUES(?,?,?,?,?,NULL,0)
		ON CONFLICT(port) DO UPDATE SET proxy_id=excluded.proxy_id, user_id=excluded.user_id,
		allocated_at=excluded.allocated_at, last_used_at=excluded.last_used_at, released_at=NULL, fixed=0`,
		port, proxyID, userID, ts(time.Now()), ts(time.Now()))
	if err != nil {
		return used, err
	}
	return used + 1, nil
}

// SetPortFixed marks or unmarks the pool entry of a proxy as pinned.
//
// The idle reclaim reads the flag from the pool, so a proxy that is pinned in
// the record has to be marked in the pool as well — otherwise the port would
// still be reclaimed while the interface claims it is retained.
func (s *Store) SetPortFixed(proxyID string, fixed bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE port_pool SET fixed=? WHERE proxy_id=? AND released_at IS NULL`,
		boolInt(fixed), proxyID)
	return err
}

// portFree reports whether the port is not reserved in the pool.
//
// A row without a release time is taken: it belongs either to a proxy or to
// another process that holds the port.
func (s *Store) portFree(port int) (bool, error) {
	var released sql.NullString
	err := s.db.QueryRow("SELECT released_at FROM port_pool WHERE port=?", port).Scan(&released)
	if errIsNoRows(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return released.Valid, nil
}

// NextFreePort returns the lowest port of the range that the pool does not
// reserve yet. It does not claim the port.
//
// The excluded ranges are skipped, so that ports reserved for another project
// are never handed out. A range is a single port or a "from-to" pair, and the
// list is a comma-separated set of them.
func (s *Store) NextFreePort(start, end int, excluded string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	skip := parseExcludedRanges(excluded)
	for port := start; port <= end; port++ {
		if skip[port] {
			continue
		}
		free, err := s.portFree(port)
		if err != nil {
			return 0, err
		}
		if free {
			return port, nil
		}
	}
	return 0, fmt.Errorf("独立端口池已满")
}

// parseExcludedRanges turns the excluded list into a set of ports.
//
// An entry is either a single port or a "from-to" pair; a pair whose end is
// below its start is swapped, so that both orders work.
func parseExcludedRanges(list string) map[int]bool {
	out := map[int]bool{}
	for _, entry := range strings.Split(list, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if idx := strings.Index(entry, "-"); idx > 0 {
			from, err1 := strconv.Atoi(strings.TrimSpace(entry[:idx]))
			to, err2 := strconv.Atoi(strings.TrimSpace(entry[idx+1:]))
			if err1 != nil || err2 != nil || from > to {
				continue
			}
			for port := from; port <= to; port++ {
				out[port] = true
			}
			continue
		}
		if port, err := strconv.Atoi(entry); err == nil {
			out[port] = true
		}
	}
	return out
}

// CountActivePorts returns the number of ports the pool holds for every
// owner together.
func (s *Store) CountActivePorts() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM port_pool WHERE released_at IS NULL AND user_id<>''`).Scan(&n)
	return n, err
}

// BlockPort marks a port as taken by another process so that the pool skips
// it. The row carries no owner, so it never counts towards a user's quota.
func (s *Store) BlockPort(port int) error {
	_, err := s.db.Exec(`INSERT INTO port_pool(port,proxy_id,user_id,allocated_at,last_used_at,released_at,fixed)
		VALUES(?,'','',?,?,NULL,0)
		ON CONFLICT(port) DO UPDATE SET proxy_id='', user_id='', released_at=NULL`,
		port, ts(time.Now()), ts(time.Now()))
	return err
}

// ReleasePort marks a port as free again.
func (s *Store) ReleasePort(port int) error {
	_, err := s.db.Exec("UPDATE port_pool SET released_at=?, proxy_id='', user_id='' WHERE port=?", ts(time.Now()), port)
	return err
}

// TouchPort records activity on an allocated port.
func (s *Store) TouchPort(port int) error {
	_, err := s.db.Exec("UPDATE port_pool SET last_used_at=? WHERE port=?", ts(time.Now()), port)
	return err
}

// ListPorts returns the current state of the individual-port pool.
func (s *Store) ListPorts() ([]PortEntry, error) {
	rows, err := s.db.Query("SELECT port,proxy_id,user_id,allocated_at,last_used_at,released_at,fixed FROM port_pool ORDER BY port ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PortEntry, 0)
	for rows.Next() {
		var e PortEntry
		var proxyID, userID sql.NullString
		var allocated, lastUsed, released sql.NullString
		if err := rows.Scan(&e.Port, &proxyID, &userID, &allocated, &lastUsed, &released, &e.Fixed); err != nil {
			return nil, err
		}
		e.ProxyID = proxyID.String
		e.UserID = userID.String
		e.AllocatedAt = parseTS(allocated)
		e.LastUsedAt = parseTS(lastUsed)
		e.ReleasedAt = parseTS(released)
		out = append(out, e)
	}
	return out, rows.Err()
}

// CountUserPorts returns how many individual ports a user currently holds.
func (s *Store) CountUserPorts(userID string) (int, error) {
	var n int
	err := s.db.QueryRow("SELECT COUNT(*) FROM port_pool WHERE user_id=? AND released_at IS NULL", userID).Scan(&n)
	return n, err
}

// MarshalJSON is used by tests to compare stored records.
func (p *Proxy) MarshalJSON() ([]byte, error) {
	type alias Proxy
	return json.Marshal((*alias)(p))
}
