// Package parser turns pasted proxy lines into structured upstream records.
//
// Four shapes are recognised, and a single paste may mix them:
//
//	address:port:username:password
//	username:password@address:port
//	address:port@username:password
//	scheme://username:password@address:port
package parser

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

// Entry is one parsed upstream proxy.
type Entry struct {
	Type     string
	Server   string
	Port     int
	Username string
	Password string
}

// ParseError describes a line that could not be understood.
type ParseError struct {
	Line   int
	Text   string
	Reason string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("第 %d 行无法解析：%s", e.Line, e.Reason)
}

// Message returns the same text as Error, for a value that is not a pointer.
func (e ParseError) Message() string {
	return fmt.Sprintf("第 %d 行无法解析：%s", e.Line, e.Reason)
}

// Parse splits the input into entries, reporting the first invalid line.
func Parse(text string) ([]Entry, error) {
	entries, problems := ParseAll(text)
	if len(problems) > 0 {
		return nil, &problems[0]
	}
	return entries, nil
}

// ParseAll splits the input into entries and collects every line that could
// not be understood.
//
// A paste of a few hundred lines rarely is perfect, so a bad line does not
// throw the whole batch away: the good lines are returned together with the
// problems, and the caller can report both.
func ParseAll(text string) ([]Entry, []ParseError) {
	var entries []Entry
	var problems []ParseError
	seen := map[string]bool{}
	for i, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		entry, err := parseLine(line)
		if err != nil {
			problems = append(problems, ParseError{Line: i + 1, Text: line, Reason: err.Error()})
			continue
		}
		key := entry.Type + "|" + entry.Server + ":" + strconv.Itoa(entry.Port) + "|" + entry.Username
		if seen[key] {
			continue
		}
		seen[key] = true
		entries = append(entries, entry)
	}
	return entries, problems
}

// parseLine recognises one of the supported formats.
func parseLine(line string) (Entry, error) {
	// Format 4 carries an explicit scheme.
	if idx := strings.Index(line, "://"); idx > 0 {
		scheme := strings.ToLower(line[:idx])
		switch scheme {
		case "http", "https", "socks5", "socks5h":
			entry, err := parseAfterScheme(line[idx+3:])
			if err != nil {
				return Entry{}, err
			}
			entry.Type = scheme
			return entry, nil
		default:
			return Entry{}, fmt.Errorf("不支持的代理协议 %q", scheme)
		}
	}

	// A line may contain "@": one side is the address, the other the account.
	if idx := strings.LastIndex(line, "@"); idx > 0 {
		left, right := line[:idx], line[idx+1:]
		entry, err := parseCredentialPair(left, right)
		if err != nil {
			return Entry{}, err
		}
		return entry, nil
	}

	// Format 1: address:port:username:password
	parts := strings.Split(line, ":")
	if len(parts) >= 2 {
		server, port, err := splitHostPort(parts[0] + ":" + parts[1])
		if err == nil {
			entry := Entry{Type: "http", Server: server, Port: port}
			if len(parts) >= 4 {
				entry.Username = parts[2]
				entry.Password = strings.Join(parts[3:], ":")
			} else if len(parts) == 3 {
				entry.Username = parts[2]
			}
			return entry, nil
		}
	}

	return Entry{}, fmt.Errorf("无法识别的格式")
}

// parseAfterScheme parses the part that follows "scheme://". The credentials
// are optional, so both "user:pass@host:port" and "host:port" are accepted,
// as well as "host:port:user:pass".
func parseAfterScheme(text string) (Entry, error) {
	if idx := strings.LastIndex(text, "@"); idx > 0 {
		left, right := text[:idx], text[idx+1:]
		entry, err := parseCredentialPair(left, right)
		if err != nil {
			return Entry{}, err
		}
		return entry, nil
	}

	parts := strings.Split(text, ":")
	if len(parts) >= 2 {
		server, port, err := splitHostPort(parts[0] + ":" + parts[1])
		if err == nil {
			entry := Entry{Server: server, Port: port}
			if len(parts) >= 4 {
				entry.Username = parts[2]
				entry.Password = strings.Join(parts[3:], ":")
			} else if len(parts) == 3 {
				entry.Username = parts[2]
			}
			return entry, nil
		}
	}
	return Entry{}, fmt.Errorf("无法识别的格式")
}

// parseCredentialPair reads the two halves of a line that carries "@".
//
// Which half holds the address is decided by the shape of the halves, not by
// the order they appear in: "1.2.3.4:8080@user:pass" and
// "user:pass@1.2.3.4:8080" mean the same thing.
func parseCredentialPair(left, right string) (Entry, error) {
	leftServer, leftPort, leftErr := splitHostPort(left)
	rightServer, rightPort, rightErr := splitHostPort(right)

	switch {
	case leftErr == nil && rightErr == nil:
		// Both halves read as "host:port": a purely numeric password is
		// indistinguishable from a port. The host part breaks the tie.
		// An IP literal is the strongest hint of an address, a DNS name a
		// weaker one, and a bare word is far more likely to be an account
		// name - so "1.2.3.4:8080@user:12345" has its address on the left,
		// while "user:12345@1.2.3.4:8080" has it on the right.
		leftRank := hostRank(leftServer)
		rightRank := hostRank(rightServer)
		switch {
		case leftRank > rightRank:
			return credentialEntry(leftServer, leftPort, right)
		default:
			// The right half wins a tie, and it also wins when neither
			// side looks like an address: two bare words cannot be told
			// apart, so the "username:password@address:port" reading is
			// the one to keep.
			return credentialEntry(rightServer, rightPort, left)
		}
	case rightErr == nil:
		return credentialEntry(rightServer, rightPort, left)
	case leftErr == nil:
		return credentialEntry(leftServer, leftPort, right)
	}

	// Neither half is an address on its own. The line may still carry a full
	// "address:port:username:password" in one half, which happens when the
	// password contains a colon.
	if server, port, username, password, ok := parseFourFields(left); ok {
		return Entry{Type: "http", Server: server, Port: port,
			Username: username, Password: password}, nil
	}
	if server, port, username, password, ok := parseFourFields(right); ok {
		return Entry{Type: "http", Server: server, Port: port,
			Username: username, Password: password}, nil
	}
	return Entry{}, fmt.Errorf("无法识别地址与端口")
}

// hostRank scores how much a host part reads like a network address:
//
//	2 - an IP literal
//	1 - a DNS name
//	0 - a bare word, which is far more likely to be an account name
//
// A colon is only counted for an IPv6 literal written without brackets.
// "user:name" has a colon too, but it is not an address.
func hostRank(host string) int {
	if host == "" {
		return 0
	}
	if net.ParseIP(host) != nil {
		return 2
	}
	if strings.Contains(host, ".") {
		return 1
	}
	if looksLikeIPv6(host) {
		return 2
	}
	return 0
}

// looksLikeIPv6 reports whether a host is an IPv6 literal written without
// brackets.
func looksLikeIPv6(host string) bool {
	if strings.Count(host, ":") < 2 {
		return false
	}
	for _, r := range host {
		if !strings.ContainsRune("0123456789abcdefABCDEF:.", r) {
			return false
		}
	}
	return true
}

// credentialEntry pairs an address with the "username:password" half of a
// line.
func credentialEntry(server string, port int, credential string) (Entry, error) {
	username, password := splitCredential(credential)
	if username == "" {
		return Entry{}, fmt.Errorf("缺少用户名或密码")
	}
	return Entry{Type: "http", Server: server, Port: port,
		Username: username, Password: password}, nil
}

// parseFourFields reads "address:port:username:password" from a text.
//
// The port has to be a number, so that a numeric password in the
// "address:port@username:password" shape is not mistaken for the address
// side of the line.
func parseFourFields(text string) (string, int, string, string, bool) {
	parts := strings.Split(text, ":")
	if len(parts) < 4 {
		return "", 0, "", "", false
	}
	port, err := strconv.Atoi(parts[1])
	if err != nil || port < 1 || port > 65535 {
		return "", 0, "", "", false
	}
	if parts[0] == "" {
		return "", 0, "", "", false
	}
	return parts[0], port, parts[2], strings.Join(parts[3:], ":"), true
}

// splitCredential splits "username:password" on the first colon.
func splitCredential(text string) (string, string) {
	sep := strings.Index(text, ":")
	if sep < 0 {
		return text, ""
	}
	return text[:sep], text[sep+1:]
}

// splitHostPort splits "host:port", tolerating bracketed IPv6 literals.
func splitHostPort(text string) (string, int, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", 0, fmt.Errorf("地址为空")
	}
	if host, portText, err := net.SplitHostPort(text); err == nil {
		port, convErr := strconv.Atoi(portText)
		if convErr != nil || port < 1 || port > 65535 {
			return "", 0, fmt.Errorf("端口无效")
		}
		return host, port, nil
	}
	// Fall back to the last colon so that unbracketed IPv6 still resolves.
	idx := strings.LastIndex(text, ":")
	if idx <= 0 || idx == len(text)-1 {
		return "", 0, fmt.Errorf("缺少端口")
	}
	host := text[:idx]
	port, err := strconv.Atoi(text[idx+1:])
	if err != nil || port < 1 || port > 65535 {
		return "", 0, fmt.Errorf("端口无效")
	}
	if host == "" {
		return "", 0, fmt.Errorf("地址为空")
	}
	return host, port, nil
}

// Name builds the display name for an imported proxy.
func Name(batch string, index int, entry Entry) string {
	base := fmt.Sprintf("%s:%d", entry.Server, entry.Port)
	if batch != "" {
		return fmt.Sprintf("%s %s %d", batch, base, index)
	}
	return fmt.Sprintf("%s %d", base, index)
}
