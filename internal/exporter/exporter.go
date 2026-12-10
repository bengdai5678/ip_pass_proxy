// Package exporter renders proxy entries in the formats the workspace offers.
package exporter

import (
	"fmt"
	"strings"

	"unicornproxy/internal/store"
)

// Format selects the output layout.
type Format string

// The supported output formats.
const (
	FormatURL      Format = "url"
	FormatText     Format = "text"
	FormatUserPass Format = "userpass"
	FormatHostPass Format = "hostpass"
)

// Protocol selects the scheme used for the entry URL.
type Protocol string

// The supported entry protocols.
const (
	ProtocolHTTP    Protocol = "http"
	ProtocolSOCKS5  Protocol = "socks5"
	ProtocolSOCKS5H Protocol = "socks5h"
)

// Options control how an entry is rendered.
type Options struct {
	Format   Format
	Protocol Protocol
	Host     string
	Port     int
}

// Entry is one rendered proxy entry.
type Entry struct {
	ProxyID  string
	Username string
	Password string
	Text     string
}

// Render produces the entry text for a single proxy.
func Render(p *store.Proxy, opts Options) Entry {
	host := opts.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := opts.Port
	if port == 0 {
		port = 18792
	}
	username := p.EndpointUsername
	password := p.EndpointPassword

	var text string
	switch opts.Format {
	case FormatText:
		text = fmt.Sprintf("%s:%d:%s:%s", host, port, username, password)
	case FormatUserPass:
		text = fmt.Sprintf("%s:%s@%s:%d", username, password, host, port)
	case FormatHostPass:
		text = fmt.Sprintf("%s:%d@%s:%s", host, port, username, password)
	default:
		scheme := string(opts.Protocol)
		if scheme == "" {
			scheme = string(ProtocolHTTP)
		}
		text = fmt.Sprintf("%s://%s:%s@%s:%d", scheme, username, password, host, port)
	}
	return Entry{ProxyID: p.ID, Username: username, Password: password, Text: text}
}

// RenderAll renders every proxy and returns the entries plus the joined text.
//
// In the individual mode each proxy owns its own port, so the port of the
// entry is taken from the proxy itself rather than from the shared options.
func RenderAll(proxies []*store.Proxy, opts Options) ([]Entry, string) {
	entries := make([]Entry, 0, len(proxies))
	lines := make([]string, 0, len(proxies))
	for _, p := range proxies {
		entry := Render(p, opts)
		if opts.Port == 0 && p.LocalPort != nil {
			entry = Render(p, Options{Format: opts.Format, Protocol: opts.Protocol,
				Host: opts.Host, Port: *p.LocalPort})
		}
		entries = append(entries, entry)
		lines = append(lines, entry.Text)
	}
	return entries, strings.Join(lines, "\n")
}
