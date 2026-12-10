package hotreload

import (
	"context"
	"fmt"
	"sync"

	"github.com/container-registry/harbor-satellite/internal/satellite/scheduler"
	"github.com/container-registry/harbor-satellite/pkg/config"
	"github.com/rs/zerolog"
)

type HotReloadManager struct {
	cm                        *config.ConfigManager
	log                       *zerolog.Logger
	ctx                       context.Context
	stateReplicationScheduler *scheduler.Scheduler
	changeCallbacks           map[config.ConfigChangeType][]config.ConfigChangeCallback
	callbackMu                sync.RWMutex
}

func NewHotReloadManager(
	ctx context.Context,
	cm *config.ConfigManager,
	log *zerolog.Logger,
	stateReplicationScheduler *scheduler.Scheduler,
) *HotReloadManager {
	manager := &HotReloadManager{
		cm:                        cm,
		log:                       log,
		ctx:                       ctx,
		stateReplicationScheduler: stateReplicationScheduler,
		changeCallbacks:           make(map[config.ConfigChangeType][]config.ConfigChangeCallback),
	}

	manager.registerCallbacks()

	return manager
}

func (hrm *HotReloadManager) registerCallbacks() {
	hrm.registerChangeCallback(config.IntervalsChanged, hrm.handleIntervalsChange)
	hrm.registerChangeCallback(config.LogLevelChanged, hrm.handleLogLevelChange)
	hrm.registerChangeCallback(config.PeerDistributionChanged, hrm.handlePeerDistributionChange)
}

func (hrm *HotReloadManager) notifyChangeCallbacks(change config.ConfigChange) []error {
	hrm.callbackMu.RLock()
	defer hrm.callbackMu.RUnlock()

	callbacks, exists := hrm.changeCallbacks[change.Type]
	if !exists {
		return nil
	}

	var errors []error
	for _, callback := range callbacks {
		if err := callback(change); err != nil {
			errors = append(errors, err)
		}
		hrm.log.Info().Str("change_type", string(change.Type)).Msg("Configuration change processed")
	}

	return errors
}

func (hrm *HotReloadManager) registerChangeCallback(changeType config.ConfigChangeType, callback config.ConfigChangeCallback) {
	hrm.callbackMu.Lock()
	defer hrm.callbackMu.Unlock()

	if hrm.changeCallbacks[changeType] == nil {
		hrm.changeCallbacks[changeType] = make([]config.ConfigChangeCallback, 0)
	}

	hrm.changeCallbacks[changeType] = append(hrm.changeCallbacks[changeType], callback)
}

func (hrm *HotReloadManager) handleIntervalsChange(change config.ConfigChange) error {
	hrm.log.Info().
		Str("type", string(change.Type)).
		Interface("old_value", change.OldValue).
		Interface("new_value", change.NewValue).
		Msg("Handling intervals change")

	if hrm.stateReplicationScheduler != nil {
		hrm.log.Info().Msg("Restarting state replication scheduler with new interval")
		err := hrm.stateReplicationScheduler.ResetIntervalFromExpr(hrm.cm.GetStateReplicationInterval())
		if err != nil {
			return fmt.Errorf("unable to restart state replication scheduler: %w", err)
		}
	}
	return nil
}

func (hrm *HotReloadManager) handleLogLevelChange(change config.ConfigChange) error {
	hrm.log.Info().
		Str("type", string(change.Type)).
		Interface("old_value", change.OldValue).
		Interface("new_value", change.NewValue).
		Msg("Handling log level change")

	newLogLevel, ok := change.NewValue.(string)
	if !ok {
		return fmt.Errorf("invalid log level type: %T", change.NewValue)
	}
	level, err := zerolog.ParseLevel(newLogLevel)
	if err != nil {
		hrm.log.Error().
			Str("provided_level", newLogLevel).
			Msg("Unknown log level. Defaulting to 'info'")
		level = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(level)
	hrm.log.Info().Str("new_level", level.String()).Msg("Log level updated successfully")

	return nil
}

func (hrm *HotReloadManager) handlePeerDistributionChange(change config.ConfigChange) error {
	hrm.log.Info().
		Str("type", string(change.Type)).
		Interface("old_value", change.OldValue).
		Interface("new_value", change.NewValue).
		Msg("Handling peer distribution change")

	oldCfg, oldOK := change.OldValue.(config.PeerDistributionConfig)
	newCfg, newOK := change.NewValue.(config.PeerDistributionConfig)

	if !oldOK || !newOK {
		hrm.log.Warn().Msg("Peer distribution change values have unexpected type")
		return nil
	}

	// Log the key changes
	if oldCfg.Enabled != newCfg.Enabled {
		hrm.log.Info().
			Bool("old_enabled", oldCfg.Enabled).
			Bool("new_enabled", newCfg.Enabled).
			Msg("Peer distribution enabled state changed")
	}
	if oldCfg.ReachoutSats != newCfg.ReachoutSats {
		hrm.log.Info().
			Str("old_reachout_sats", oldCfg.ReachoutSats).
			Str("new_reachout_sats", newCfg.ReachoutSats).
			Msg("Peer distribution reachout_sats changed")
	}
	if oldCfg.Timeout != newCfg.Timeout {
		hrm.log.Info().
			Str("old_timeout", oldCfg.Timeout).
			Str("new_timeout", newCfg.Timeout).
			Msg("Peer distribution timeout changed")
	}
	if oldCfg.Concurrency != newCfg.Concurrency {
		hrm.log.Info().
			Int("old_concurrency", oldCfg.Concurrency).
			Int("new_concurrency", newCfg.Concurrency).
			Msg("Peer distribution concurrency changed")
	}
	if len(oldCfg.LocalGroups) != len(newCfg.LocalGroups) || !stringSliceEqual(oldCfg.LocalGroups, newCfg.LocalGroups) {
		hrm.log.Info().
			Strs("old_local_groups", oldCfg.LocalGroups).
			Strs("new_local_groups", newCfg.LocalGroups).
			Msg("Peer distribution local_groups changed")
	}
	if len(oldCfg.StaticPeers) != len(newCfg.StaticPeers) {
		hrm.log.Info().
			Int("old_static_peers_count", len(oldCfg.StaticPeers)).
			Int("new_static_peers_count", len(newCfg.StaticPeers)).
			Msg("Peer distribution static_peers count changed")
	}
	if len(oldCfg.GCPeers) != len(newCfg.GCPeers) {
		hrm.log.Info().
			Int("old_gc_peers_count", len(oldCfg.GCPeers)).
			Int("new_gc_peers_count", len(newCfg.GCPeers)).
			Msg("Peer distribution gc_peers count changed")
	}

	// The peer distribution config is read dynamically on each replication tick
	// via cm.GetPeerDistributionConfig(), so no further action is needed here.
	// The next state replication cycle will automatically pick up the new configuration.

	return nil
}

func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (hrm *HotReloadManager) SetStateReplicationScheduler(stateReplicationScheduler *scheduler.Scheduler) {
	hrm.stateReplicationScheduler = stateReplicationScheduler
}

func (hrm *HotReloadManager) ProcessConfigChanges(changes []config.ConfigChange) error {
	hrm.log.Info().Int("change_count", len(changes)).Msg("Processing configuration changes")

	var errors []error

	for _, change := range changes {
		hrm.log.Debug().
			Str("change_type", string(change.Type)).
			Interface("old_value", change.OldValue).
			Interface("new_value", change.NewValue).
			Msg("Processing configuration change")

		errors = append(errors, hrm.notifyChangeCallbacks(change)...)
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors occurred while processing configuration changes: %v", errors)
	}

	hrm.log.Info().Msg("All configuration changes processed successfully")

	return nil
}
