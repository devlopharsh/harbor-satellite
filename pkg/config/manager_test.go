package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfigManager_detectChangesAudit(t *testing.T) {
	cm := &ConfigManager{}
	base := func() *Config {
		c := &Config{}
		c.AppConfig.Audit = AuditConfig{
			Enabled: true,
			Syslog:  SyslogAudit{Target: "file", File: SyslogAuditFile{Path: "/a.log"}},
		}
		return c
	}

	t.Run("identical audit config yields no change", func(t *testing.T) {
		require.Empty(t, cm.detectChanges(base(), base()))
	})

	t.Run("toggling enabled is detected as an audit change", func(t *testing.T) {
		next := base()
		next.AppConfig.Audit.Enabled = false
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, AuditConfigChanged, changes[0].Type)
	})

	t.Run("changing the syslog file path is detected as an audit change", func(t *testing.T) {
		next := base()
		next.AppConfig.Audit.Syslog.File.Path = "/b.log"
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, AuditConfigChanged, changes[0].Type)
	})

	t.Run("changing the syslog target is detected as an audit change", func(t *testing.T) {
		next := base()
		next.AppConfig.Audit.Syslog.Target = "daemon"
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, AuditConfigChanged, changes[0].Type)
	})
}

func TestConfigManager_detectChangesPeerDistribution(t *testing.T) {
	cm := &ConfigManager{}

	peer := PeerDescriptor{
		ID:     "satellite-a",
		URL:    URL("https://satellite-a.example:5000"),
		Groups: []string{"edge-site-a"},
	}

	base := func() *Config {
		return &Config{
			AppConfig: AppConfig{
				PeerDistribution: PeerDistributionConfig{
					Enabled:      true,
					LocalGroups:  []string{"edge-site-a"},
					StaticPeers:  []PeerDescriptor{peer},
					ReachoutSats: "group",
					Timeout:      "30s",
					Retries:      intPtr(1),
					Concurrency:  2,
				},
			},
		}
	}

	t.Run("identical peer distribution config yields no change", func(t *testing.T) {
		require.Empty(t, cm.detectChanges(base(), base()))
	})

	t.Run("toggling enabled is detected as a peer distribution change", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.Enabled = false
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("changing reachout_sats is detected", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.ReachoutSats = "global"
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("changing timeout is detected", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.Timeout = "60s"
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("changing concurrency is detected", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.Concurrency = 4
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("changing retries is detected", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.Retries = intPtr(2)
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("changing local_groups is detected", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.LocalGroups = []string{"edge-site-a", "edge-site-b"}
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("adding static peer is detected", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.StaticPeers = append(next.AppConfig.PeerDistribution.StaticPeers, PeerDescriptor{
			ID:     "satellite-b",
			URL:    URL("https://satellite-b.example:5000"),
			Groups: []string{"edge-site-b"},
		})
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("changing static peer content is detected", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.StaticPeers[0].Groups = []string{"different-group"}
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("changing gc_peers is detected", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.GCPeers = []PeerDescriptor{{
			ID:     "gc-peer",
			URL:    URL("https://gc.example:5000"),
			Groups: []string{"edge-site-a"},
		}}
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})

	t.Run("multiple changes detected as single peer distribution change", func(t *testing.T) {
		next := base()
		next.AppConfig.PeerDistribution.Enabled = false
		next.AppConfig.PeerDistribution.ReachoutSats = "global"
		changes := cm.detectChanges(base(), next)
		require.Len(t, changes, 1)
		require.Equal(t, PeerDistributionChanged, changes[0].Type)
	})
}

func writeTempConfig(t *testing.T, data any) string {
	tempDir := t.TempDir()
	path := filepath.Join(tempDir, "config.json")

	bytes, err := json.Marshal(data)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, bytes, 0o600))

	return path
}

func TestInitConfigManager(t *testing.T) {
	validConfig := Config{
		AppConfig: AppConfig{
			GroundControlURL: "http://localhost",
			LogLevel:         "info",
		},
	}
	validConfigPath := writeTempConfig(t, validConfig)

	invalidConfigPath := filepath.Join(t.TempDir(), "invalid.json")
	fmt.Println(validConfigPath)
	require.NoError(t, os.WriteFile(invalidConfigPath, []byte("not-json"), 0o600))

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "Success", path: validConfigPath, wantErr: false},
		{name: "FileMissing", path: "/non/existent/path.json", wantErr: false}, // missing file uses defaults
		{name: "InvalidJSON", path: invalidConfigPath, wantErr: true},
	}

	token := "dummy-token"
	ground_control_url := "http://groundcontrol"

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := InitConfigManager(token, ground_control_url, tt.path, "", false, false)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestConfigManager_WriteConfig(t *testing.T) {
	cfg := &Config{
		AppConfig: AppConfig{
			LogLevel: "info",
		},
	}
	path := filepath.Join(t.TempDir(), "config.json")
	cm, err := NewConfigManager(path, "", "", "", false, cfg)
	require.NoError(t, err)

	t.Run("SuccessfulWrite", func(t *testing.T) {
		cm.With(func(c *Config) {
			c.AppConfig.LogLevel = "warn"
		})
		require.NoError(t, cm.WriteConfig())

		data, err := os.ReadFile(filepath.Clean(path))
		require.NoError(t, err)

		var saved Config
		require.NoError(t, json.Unmarshal(data, &saved))
		require.Equal(t, "warn", saved.AppConfig.LogLevel)
	})
}
