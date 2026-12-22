package external

// Owns: the HTTP client for user-supplied URLs, blocking private and metadata addresses.
// Does not own: what is sent (llm_service.go, tavily_service.go).

import (
    "errors"
    "fmt"
    "net"
    "net/http"
    "net/netip"
    "syscall"
    "time"
)

var ErrBlockedAddress = errors.New("this address is on a private or local network and is not allowed")

var blockedPrefixes = []netip.Prefix{
    netip.MustParsePrefix("100.64.0.0/10"),
    netip.MustParsePrefix("192.0.0.0/24"),
    netip.MustParsePrefix("198.18.0.0/15"),
    netip.MustParsePrefix("64:ff9b::/96"),
}

func IsPublicAddr(ip netip.Addr) bool {
    ip = ip.Unmap()
    if !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
        ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() || ip.IsMulticast() {
        return false
    }

    for _, prefix := range blockedPrefixes {
        if prefix.Contains(ip) {
            return false
        }
    }

    return true
}

func SafeHTTPClient(allowPrivate bool, timeout time.Duration) *http.Client {
    dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
    if !allowPrivate {
        dialer.Control = func(_, address string, _ syscall.RawConn) error {
            host, _, err := net.SplitHostPort(address)
            if err != nil {
                return err
            }

            ip, err := netip.ParseAddr(host)
            if err != nil || !IsPublicAddr(ip) {
                return ErrBlockedAddress
            }

            return nil
        }
    }

    transport := &http.Transport{
        Proxy: nil,
        DialContext: dialer.DialContext,
        TLSHandshakeTimeout: 10 * time.Second,
        ResponseHeaderTimeout: 2 * time.Minute,
        MaxIdleConns: 50,
        IdleConnTimeout: 90 * time.Second,
    }

    return &http.Client{
        Timeout: timeout,
        Transport: transport,
        CheckRedirect: func(request *http.Request, via []*http.Request) error {
            if len(via) >= 3 {
                return fmt.Errorf("too many redirects")
            }

            return nil
        },
    }
}
