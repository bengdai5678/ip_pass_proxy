// Package config holds runtime configuration for the Unicorn Proxy server.
package config

import (
	"flag"
	"os"
	"strconv"
	"time"
)

// Config is the complete server configuration.
type Config struct {
	Addr               string
	DBPath             string
	PublicHost         string
	SharedPort         int
	PortRangeStart     int
	PortRangeEnd       int
	IdleMinutes        int
	PerUserLimit       int
	SessionTTL         time.Duration
	CheckTimeout       time.Duration
	MaxImportBytes     int64
	MaxImportRows      int
	MaxExportRows      int
	AllowRegistration  bool
	InvitationRequired bool
	ActivationRequired bool
	UpstreamTimeout    time.Duration
}

// Load builds a Config from environment variables, overridable by flags.
func Load() *Config {
	c := &Config{
		Addr:               env("UP_ADDR", ":8080"),
		DBPath:             env("UP_DB", "unicorn.db"),
		PublicHost:         env("UP_PUBLIC_HOST", ""),
		SharedPort:         envInt("UP_SHARED_PORT", 18792),
		PortRangeStart:     envInt("UP_PORT_START", 20000),
		PortRangeEnd:       envInt("UP_PORT_END", 20999),
		IdleMinutes:        envInt("UP_IDLE_MINUTES", 60),
		PerUserLimit:       envInt("UP_PER_USER_PORT_LIMIT", 200),
		SessionTTL:         time.Duration(envInt("UP_SESSION_TTL_HOURS", 24*14)) * time.Hour,
		CheckTimeout:       time.Duration(envInt("UP_CHECK_TIMEOUT_SECONDS", 15)) * time.Second,
		MaxImportBytes:     int64(envInt("UP_MAX_IMPORT_KB", 2048)) * 1024,
		MaxImportRows:      envInt("UP_MAX_IMPORT_ROWS", 2000),
		MaxExportRows:      envInt("UP_MAX_EXPORT_ROWS", 1000),
		AllowRegistration:  envBool("UP_ALLOW_REGISTRATION", true),
		InvitationRequired: envBool("UP_INVITATION_REQUIRED", true),
		ActivationRequired: envBool("UP_ACTIVATION_REQUIRED", true),
		UpstreamTimeout:    time.Duration(envInt("UP_UPSTREAM_TIMEOUT_SECONDS", 30)) * time.Second,
	}

	// Some hosting platforms provide the HTTP port through PORT. An explicit
	// UP_ADDR takes precedence so the process can still be pinned to a chosen
	// address.
	if port := os.Getenv("PORT"); port != "" && os.Getenv("UP_ADDR") == "" {
		c.Addr = ":" + port
	}

	flag.StringVar(&c.Addr, "addr", c.Addr, "HTTP listen address")
	flag.StringVar(&c.DBPath, "db", c.DBPath, "SQLite database path")
	flag.StringVar(&c.PublicHost, "public-host", c.PublicHost, "Public host advertised in proxy entries")
	flag.IntVar(&c.SharedPort, "shared-port", c.SharedPort, "Shared proxy entry port")
	flag.IntVar(&c.PortRangeStart, "port-start", c.PortRangeStart, "First port of the individual port pool")
	flag.IntVar(&c.PortRangeEnd, "port-end", c.PortRangeEnd, "Last port of the individual port pool")
	flag.IntVar(&c.IdleMinutes, "idle-minutes", c.IdleMinutes, "Idle minutes before an individual port is reclaimed")
	flag.IntVar(&c.PerUserLimit, "per-user-limit", c.PerUserLimit, "Maximum individual ports per user")
	flag.Parse()
	return c
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
