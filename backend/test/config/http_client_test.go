package config_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/config"
    "net/netip"
    "testing"
)

func TestIsPublicAddr_RejectsPrivateRanges(t *testing.T) {
    for addr, want := range map[string]bool{
        "8.8.8.8": true, "2606:4700::1111": true,
        "127.0.0.1": false, "10.1.2.3": false, "192.168.1.1": false, "172.16.0.1": false,
        "169.254.169.254": false, "100.64.0.1": false, "::1": false, "fd00::1": false,
        "::ffff:127.0.0.1": false, "0.0.0.0": false,
    } {
        if got := config.IsPublicAddr(netip.MustParseAddr(addr)); got != want {
            t.Errorf("expected %s public=%v, got %v", addr, want, got)
        }
    }
}
