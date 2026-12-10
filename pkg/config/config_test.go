package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPeerDistributionEqual(t *testing.T) {
	basePeer := PeerDescriptor{
		ID:       "satellite-a",
		URL:      URL("https://satellite-a.example:5000"),
		Groups:   []string{"edge-site-a"},
		Username: "operator",
		Password: "secret",
		TLS: TLSConfig{
			CAFile: "/certs/ca.pem",
		},
	}

	baseCfg := PeerDistributionConfig{
		Enabled:      true,
		LocalGroups:  []string{"edge-site-a"},
		StaticPeers:  []PeerDescriptor{basePeer},
		GCPeers:      []PeerDescriptor{},
		ReachoutSats: "group",
		Timeout:      "30s",
		Retries:      intPtr(1),
		Concurrency:  2,
	}

	tests := []struct {
		name     string
		a        PeerDistributionConfig
		b        PeerDistributionConfig
		expected bool
	}{
		{
			name:     "identical configs are equal",
			a:        baseCfg,
			b:        baseCfg,
			expected: true,
		},
		{
			name: "enabled state differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.Enabled = false; return c }(),
			expected: false,
		},
		{
			name: "reachout_sats differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.ReachoutSats = "global"; return c }(),
			expected: false,
		},
		{
			name: "timeout differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.Timeout = "60s"; return c }(),
			expected: false,
		},
		{
			name: "concurrency differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.Concurrency = 4; return c }(),
			expected: false,
		},
		{
			name: "retries differs (pointer)",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.Retries = intPtr(2); return c }(),
			expected: false,
		},
		{
			name: "retries nil vs zero",
			a:    func() PeerDistributionConfig { c := baseCfg; c.Retries = nil; return c }(),
			b:    func() PeerDistributionConfig { c := baseCfg; c.Retries = intPtr(0); return c }(),
			expected: false,
		},
		{
			name: "local_groups differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.LocalGroups = []string{"edge-site-a", "edge-site-b"}; return c }(),
			expected: false,
		},
		{
			name: "static_peers count differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.StaticPeers = []PeerDescriptor{basePeer, {ID: "satellite-b", URL: URL("https://satellite-b.example:5000")}}; return c }(),
			expected: false,
		},
		{
			name: "static_peers content differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.StaticPeers = []PeerDescriptor{{ID: "satellite-c", URL: URL("https://satellite-c.example:5000")}}; return c }(),
			expected: false,
		},
		{
			name: "gc_peers differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.GCPeers = []PeerDescriptor{{ID: "gc-peer", URL: URL("https://gc.example:5000")}}; return c }(),
			expected: false,
		},
		{
			name: "peer ID differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.StaticPeers = []PeerDescriptor{{ID: "different-id", URL: URL("https://satellite-a.example:5000")}}; return c }(),
			expected: false,
		},
		{
			name: "peer URL differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.StaticPeers = []PeerDescriptor{{ID: "satellite-a", URL: URL("https://different.example:5000")}}; return c }(),
			expected: false,
		},
		{
			name: "peer username differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.StaticPeers = []PeerDescriptor{{ID: "satellite-a", URL: URL("https://satellite-a.example:5000"), Username: "different"}}; return c }(),
			expected: false,
		},
		{
			name: "peer password differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.StaticPeers = []PeerDescriptor{{ID: "satellite-a", URL: URL("https://satellite-a.example:5000"), Password: "different"}}; return c }(),
			expected: false,
		},
		{
			name: "peer groups differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.StaticPeers = []PeerDescriptor{{ID: "satellite-a", URL: URL("https://satellite-a.example:5000"), Groups: []string{"different-group"}}}; return c }(),
			expected: false,
		},
		{
			name: "peer TLS differs",
			a:    baseCfg,
			b:    func() PeerDistributionConfig { c := baseCfg; c.StaticPeers = []PeerDescriptor{{ID: "satellite-a", URL: URL("https://satellite-a.example:5000"), TLS: TLSConfig{CAFile: "/different/ca.pem"}}}; return c }(),
			expected: false,
		},
		{
			name: "empty configs are equal",
			a:        PeerDistributionConfig{},
			b:        PeerDistributionConfig{},
			expected: true,
		},
		{
			name: "both disabled with different defaults still equal if not present",
			a: func() PeerDistributionConfig {
				c := baseCfg
				c.Enabled = false
				c.present = true
				return c
			}(),
			b: func() PeerDistributionConfig {
				c := baseCfg
				c.Enabled = false
				c.present = true
				return c
			}(),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := peerDistributionEqual(tt.a, tt.b)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestPeerDescriptorEqual(t *testing.T) {
	basePeer := PeerDescriptor{
		ID:       "satellite-a",
		URL:      URL("https://satellite-a.example:5000"),
		Groups:   []string{"edge-site-a"},
		Username: "operator",
		Password: "secret",
		TLS: TLSConfig{
			CAFile: "/certs/ca.pem",
		},
	}

	tests := []struct {
		name     string
		a        PeerDescriptor
		b        PeerDescriptor
		expected bool
	}{
		{
			name:     "identical peers are equal",
			a:        basePeer,
			b:        basePeer,
			expected: true,
		},
		{
			name:     "different ID",
			a:        basePeer,
			b:        PeerDescriptor{ID: "different", URL: basePeer.URL, Groups: basePeer.Groups, Username: basePeer.Username, Password: basePeer.Password, TLS: basePeer.TLS},
			expected: false,
		},
		{
			name:     "different URL",
			a:        basePeer,
			b:        PeerDescriptor{ID: basePeer.ID, URL: URL("https://different.example:5000"), Groups: basePeer.Groups, Username: basePeer.Username, Password: basePeer.Password, TLS: basePeer.TLS},
			expected: false,
		},
		{
			name:     "different groups",
			a:        basePeer,
			b:        PeerDescriptor{ID: basePeer.ID, URL: basePeer.URL, Groups: []string{"different"}, Username: basePeer.Username, Password: basePeer.Password, TLS: basePeer.TLS},
			expected: false,
		},
		{
			name:     "different TLS",
			a:        basePeer,
			b:        PeerDescriptor{ID: basePeer.ID, URL: basePeer.URL, Groups: basePeer.Groups, Username: basePeer.Username, Password: basePeer.Password, TLS: TLSConfig{CAFile: "/different/ca.pem"}},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := peerDescriptorEqual(tt.a, tt.b)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestTLSConfigEqual(t *testing.T) {
	tests := []struct {
		name     string
		a        TLSConfig
		b        TLSConfig
		expected bool
	}{
		{
			name:     "identical TLS configs are equal",
			a:        TLSConfig{CertFile: "/a.crt", KeyFile: "/a.key", CAFile: "/ca.crt", SkipVerify: true},
			b:        TLSConfig{CertFile: "/a.crt", KeyFile: "/a.key", CAFile: "/ca.crt", SkipVerify: true},
			expected: true,
		},
		{
			name:     "different cert file",
			a:        TLSConfig{CertFile: "/a.crt", KeyFile: "/a.key", CAFile: "/ca.crt"},
			b:        TLSConfig{CertFile: "/b.crt", KeyFile: "/a.key", CAFile: "/ca.crt"},
			expected: false,
		},
		{
			name:     "different key file",
			a:        TLSConfig{CertFile: "/a.crt", KeyFile: "/a.key", CAFile: "/ca.crt"},
			b:        TLSConfig{CertFile: "/a.crt", KeyFile: "/b.key", CAFile: "/ca.crt"},
			expected: false,
		},
		{
			name:     "different CA file",
			a:        TLSConfig{CertFile: "/a.crt", KeyFile: "/a.key", CAFile: "/ca.crt"},
			b:        TLSConfig{CertFile: "/a.crt", KeyFile: "/a.key", CAFile: "/other.crt"},
			expected: false,
		},
		{
			name:     "different skip verify",
			a:        TLSConfig{SkipVerify: true},
			b:        TLSConfig{SkipVerify: false},
			expected: false,
		},
		{
			name:     "empty TLS configs are equal",
			a:        TLSConfig{},
			b:        TLSConfig{},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tlsConfigEqual(tt.a, tt.b)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestIntPtrEqual(t *testing.T) {
	tests := []struct {
		name     string
		a        *int
		b        *int
		expected bool
	}{
		{
			name:     "both nil",
			a:        nil,
			b:        nil,
			expected: true,
		},
		{
			name:     "both same value",
			a:        intPtr(1),
			b:        intPtr(1),
			expected: true,
		},
		{
			name:     "different values",
			a:        intPtr(1),
			b:        intPtr(2),
			expected: false,
		},
		{
			name:     "one nil one not",
			a:        intPtr(1),
			b:        nil,
			expected: false,
		},
		{
			name:     "one nil one zero",
			a:        intPtr(0),
			b:        nil,
			expected: false,
		},
		{
			name:     "both zero",
			a:        intPtr(0),
			b:        intPtr(0),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := intPtrEqual(tt.a, tt.b)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestStringSliceEqual(t *testing.T) {
	tests := []struct {
		name     string
		a        []string
		b        []string
		expected bool
	}{
		{
			name:     "both nil",
			a:        nil,
			b:        nil,
			expected: true,
		},
		{
			name:     "both empty",
			a:        []string{},
			b:        []string{},
			expected: true,
		},
		{
			name:     "identical slices",
			a:        []string{"a", "b", "c"},
			b:        []string{"a", "b", "c"},
			expected: true,
		},
		{
			name:     "different length",
			a:        []string{"a", "b"},
			b:        []string{"a", "b", "c"},
			expected: false,
		},
		{
			name:     "different content",
			a:        []string{"a", "b"},
			b:        []string{"a", "c"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stringSliceEqual(tt.a, tt.b)
			require.Equal(t, tt.expected, result)
		})
	}
}