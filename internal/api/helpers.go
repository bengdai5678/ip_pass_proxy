package api

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"unicornproxy/internal/parser"
)

// bridgeEntry is one relay node parsed from a subscription.
type bridgeEntry struct {
	Name     string
	Type     string
	Server   string
	Port     int
	Username string
	Password string
	// Supported reports whether the workspace can dial this node. A node of
	// a protocol the forwarder cannot speak is kept in the list, but it is
	// marked as unsupported instead of being offered as a working relay.
	Supported bool
}

// parseBridgeEntries reads relay nodes from a Clash-style YAML document or a
// plain list of proxy lines.
func parseBridgeEntries(text string) ([]bridgeEntry, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("订阅内容为空。")
	}
	if strings.Contains(text, "proxies:") {
		return parseClashProxies(text)
	}
	entries, err := parser.Parse(text)
	if err != nil {
		return nil, err
	}
	out := make([]bridgeEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, bridgeEntry{
			Name: fmt.Sprintf("%s:%d", entry.Server, entry.Port), Type: entry.Type,
			Server: entry.Server, Port: entry.Port, Username: entry.Username,
			Password: entry.Password, Supported: true,
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("没有解析到可用的节点。")
	}
	return out, nil
}

// parseClashProxies extracts the proxies list from a Clash configuration.
func parseClashProxies(text string) ([]bridgeEntry, error) {
	var out []bridgeEntry
	inList := false
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !inList {
			if strings.HasPrefix(trimmed, "proxies:") {
				inList = true
			}
			continue
		}
		// A new top-level key ends the list.
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "-") {
			break
		}
		if !strings.HasPrefix(trimmed, "- ") {
			continue
		}
		entry, err := parseClashProxy(strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")))
		if err != nil {
			continue
		}
		out = append(out, entry)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("配置中没有可用的节点。")
	}
	return out, nil
}

// parseClashProxy parses a single Clash proxy mapping.
func parseClashProxy(text string) (bridgeEntry, error) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "{") {
		return bridgeEntry{}, fmt.Errorf("无法解析节点")
	}
	text = strings.TrimSuffix(strings.TrimPrefix(text, "{"), "}")
	fields := map[string]string{}
	for _, part := range splitClashFields(text) {
		key, value, found := strings.Cut(part, ":")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		fields[key] = value
	}
	server := fields["server"]
	if server == "" {
		return bridgeEntry{}, fmt.Errorf("缺少 server")
	}
	port, err := strconv.Atoi(fields["port"])
	if err != nil || port <= 0 {
		return bridgeEntry{}, fmt.Errorf("缺少 port")
	}
	kind := strings.ToLower(fields["type"])
	supported := true
	switch kind {
	case "socks5", "socks5h":
		kind = "socks5"
	case "http", "https":
	case "ss", "ssr", "vmess", "trojan", "vless", "hysteria", "hysteria2", "tuic", "snell", "anytls":
		// The forwarder speaks HTTP, HTTPS and SOCKS5. A node of any other
		// protocol is kept, but it cannot carry a connection and is marked
		// as unsupported. Offering it as a working relay would show a node
		// that never connects.
		supported = false
	default:
		kind = "socks5"
	}
	name := fields["name"]
	if name == "" {
		name = fmt.Sprintf("%s:%d", server, port)
	}
	return bridgeEntry{
		Name: name, Type: kind, Server: server, Port: port,
		Username: fields["username"], Password: fields["password"],
		Supported: supported,
	}, nil
}

// splitClashFields splits a mapping body on commas that are not inside quotes.
func splitClashFields(text string) []string {
	var parts []string
	var current strings.Builder
	inQuote := byte(0)
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case inQuote != 0:
			if c == inQuote {
				inQuote = 0
			}
			current.WriteByte(c)
		case c == '\'' || c == '"':
			inQuote = c
			current.WriteByte(c)
		case c == ',':
			parts = append(parts, current.String())
			current.Reset()
		default:
			current.WriteByte(c)
		}
	}
	if strings.TrimSpace(current.String()) != "" {
		parts = append(parts, current.String())
	}
	return parts
}

// detectLocalAddresses returns the outbound IPv4 and IPv6 addresses.
func detectLocalAddresses() (string, string) {
	var ipv4, ipv6 string
	if conn, err := net.Dial("udp", "8.8.8.8:80"); err == nil {
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
			if v4 := addr.IP.To4(); v4 != nil {
				ipv4 = v4.String()
			}
		}
	}
	if conn, err := net.Dial("udp", "[2001:4860:4860::8888]:80"); err == nil {
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && addr.IP.To4() == nil {
			ipv6 = addr.IP.String()
		}
	}
	return ipv4, ipv6
}

// hostFromURL extracts the hostname of a URL, used by the import helpers.
func hostFromURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return parsed.Hostname()
}
