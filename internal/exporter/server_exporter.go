package exporter

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"

	"unicornproxy/internal/store"
)

// ServerFormat selects the layout of a server-node entry.
type ServerFormat string

// The server-node output formats the workspace offers.
const (
	ServerFormatHTTP     ServerFormat = "http"
	ServerFormatSOCKS5   ServerFormat = "socks5"
	ServerFormatSOCKS5H  ServerFormat = "socks5h"
	ServerFormatSS       ServerFormat = "ss"
	ServerFormatFour     ServerFormat = "four"
	ServerFormatUserPass ServerFormat = "userpass"
	ServerFormatHostPass ServerFormat = "hostpass"
	ServerFormatClash    ServerFormat = "clash"
)

// ServerOptions control how a server-node entry is rendered.
type ServerOptions struct {
	Format ServerFormat
	// Host is the public address clients connect to.
	Host string
	// Port is the shared proxy port of the node.
	Port int
}

// RenderServerNode produces the entry text for a single server node.
//
// The node owns the credentials and the Shadowsocks entry, so the rendering
// covers both the HTTP/SOCKS5 family and the A-compatible Shadowsocks URL.
func RenderServerNode(n *store.ServerNode, opts ServerOptions) string {
	host := opts.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := opts.Port
	if port == 0 {
		port = n.Port
	}
	if port == 0 {
		port = 18792
	}
	username := n.EndpointUsername
	password := n.EndpointPassword

	switch opts.Format {
	case ServerFormatSS:
		if !n.SSEnabled || n.SSPort == 0 {
			return ""
		}
		return shadowsocksURL(n, host)
	case ServerFormatClash:
		return clashYAML(n, host, port)
	case ServerFormatFour:
		return fmt.Sprintf("%s:%d:%s:%s", host, port, username, password)
	case ServerFormatUserPass:
		return fmt.Sprintf("%s:%s@%s:%d", username, password, host, port)
	case ServerFormatHostPass:
		return fmt.Sprintf("%s:%d@%s:%s", host, port, username, password)
	case ServerFormatSOCKS5H:
		return fmt.Sprintf("socks5h://%s:%s@%s:%d", username, password, host, port)
	case ServerFormatSOCKS5:
		return fmt.Sprintf("socks5://%s:%s@%s:%d", username, password, host, port)
	default:
		return fmt.Sprintf("http://%s:%s@%s:%d", username, password, host, port)
	}
}

// shadowsocksURL renders the A-compatible Shadowsocks URL of a node.
//
// The user info uses the WebSocket-safe base64 form, which is what Clash and
// the A project expect for a node imported as a ss:// link.
func shadowsocksURL(n *store.ServerNode, host string) string {
	method := n.SSMethod
	if method == "" {
		method = "aes-256-gcm"
	}
	// The legacy plain form is "base64(method:password)@host:port"; the
	// 2022 form base64-encodes the whole user info. The plain form is the
	// one the A project uses, so it is the default here.
	userInfo := base64.RawURLEncoding.EncodeToString([]byte(method + ":" + n.SSPassword))
	return fmt.Sprintf("ss://%s@%s:%d#%s", userInfo, host, n.SSPort, url.QueryEscape(n.Name))
}

// clashYAML renders a Clash configuration that carries both the HTTP/SOCKS5
// entry and the optional Shadowsocks entry of the node.
func clashYAML(n *store.ServerNode, host string, port int) string {
	var b strings.Builder
	b.WriteString("mixed-port: 7890\n")
	b.WriteString("allow-lan: false\n")
	b.WriteString("mode: rule\n")
	b.WriteString("log-level: info\n")
	b.WriteString("proxies:\n")
	name := n.Name
	if name == "" {
		name = "unicorn-node"
	}
	fmt.Fprintf(&b, "  - name: %q\n", name+" HTTP")
	b.WriteString("    type: http\n")
	fmt.Fprintf(&b, "    server: %s\n", host)
	fmt.Fprintf(&b, "    port: %d\n", port)
	fmt.Fprintf(&b, "    username: %q\n", n.EndpointUsername)
	fmt.Fprintf(&b, "    password: %q\n", n.EndpointPassword)
	fmt.Fprintf(&b, "  - name: %q\n", name+" SOCKS5")
	b.WriteString("    type: socks5\n")
	fmt.Fprintf(&b, "    server: %s\n", host)
	fmt.Fprintf(&b, "    port: %d\n", port)
	fmt.Fprintf(&b, "    username: %q\n", n.EndpointUsername)
	fmt.Fprintf(&b, "    password: %q\n", n.EndpointPassword)
	if n.SSEnabled && n.SSPort != 0 {
		method := n.SSMethod
		if method == "" {
			method = "aes-256-gcm"
		}
		fmt.Fprintf(&b, "  - name: %q\n", name+" SS")
		b.WriteString("    type: ss\n")
		fmt.Fprintf(&b, "    server: %s\n", host)
		fmt.Fprintf(&b, "    port: %d\n", n.SSPort)
		fmt.Fprintf(&b, "    cipher: %s\n", method)
		fmt.Fprintf(&b, "    password: %q\n", n.SSPassword)
		if n.SSUDP {
			b.WriteString("    udp: true\n")
		}
	}
	b.WriteString("proxy-groups:\n")
	b.WriteString("  - name: PROXY\n")
	b.WriteString("    type: select\n")
	b.WriteString("    proxies:\n")
	fmt.Fprintf(&b, "      - %q\n", name+" HTTP")
	fmt.Fprintf(&b, "      - %q\n", name+" SOCKS5")
	if n.SSEnabled && n.SSPort != 0 {
		fmt.Fprintf(&b, "      - %q\n", name+" SS")
	}
	b.WriteString("rules:\n")
	b.WriteString("  - MATCH,PROXY\n")
	return b.String()
}
