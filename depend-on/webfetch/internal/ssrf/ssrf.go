package ssrf

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
	"time"
)

const MaxURLLength = 2000

func ValidateURL(raw string) (*url.URL, error) {
	if len(raw) > MaxURLLength {
		return nil, errors.New("invalid url: too long")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("invalid url: parse failed")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("invalid url: scheme must be http or https")
	}
	if parsed.User != nil {
		return nil, errors.New("invalid url: userinfo is not allowed")
	}
	host := parsed.Hostname()
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return nil, errors.New("invalid url: hostname not public")
	}
	return parsed, nil
}

func CheckHostIsPublic(ctx context.Context, hostname string, timeout time.Duration) error {
	if hostname == "" {
		return errors.New("empty hostname")
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, hostname)
	if err != nil {
		return errors.New("hostname not resolvable")
	}
	for _, a := range addrs {
		if !isPublicIP(a.IP) {
			return errors.New("hostname resolves to private/loopback ip")
		}
	}
	return nil
}

func isPublicIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsLinkLocalMulticast() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.IsPrivate() {
		return false
	}
	// IPv6 unique local addresses (fc00::/7) are considered private by IsPrivate in modern Go,
	// but keep this here for clarity.
	if ip.To4() == nil && strings.HasPrefix(strings.ToLower(ip.String()), "fc") {
		return false
	}
	return true
}

