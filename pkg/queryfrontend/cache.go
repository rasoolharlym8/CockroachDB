package queryfrontend

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
)

// Request represents a PromQL query request.
type Request struct {
	Query    string
	Start    int64
	End      int64
	Step     int64
	TenantID string
	Hash     string
}

// ShardConfig represents the active shard assignment for a tenant.
type ShardConfig struct {
	TenantID    string
	ShardIDs    []int
	Epoch       int64
	RoutingHash string
}

// ShardStateManager manages shard configurations atomically.
type ShardStateManager struct {
	mu      sync.RWMutex
	configs map[string]*ShardConfig
}

func NewShardStateManager() *ShardStateManager {
	return &ShardStateManager{configs: make(map[string]*ShardConfig)}
}

func (m *ShardStateManager) GetShardConfig(tenantID string) *ShardConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.configs[tenantID]
}

func (m *ShardStateManager) UpdateShardConfig(cfg *ShardConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.configs[cfg.TenantID] = cfg
}

// GenerateKey creates a topology-aware cache key incorporating shard epoch.
// Format: tenantID:epoch:routingHash:requestHash
func GenerateKey(req Request, shardCfg *ShardConfig) string {
	if shardCfg == nil {
		return fmt.Sprintf("%s:0:default:%s", req.TenantID, hashRequest(req))
	}
	return fmt.Sprintf("%s:%d:%s:%s", req.TenantID, shardCfg.Epoch, shardCfg.RoutingHash, hashRequest(req))
}

func hashRequest(req Request) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s:%d:%d:%d:%s", req.Query, req.Start, req.End, req.Step, req.Hash)
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// ValidateConsistency checks if shard config changed mid-flight.
func ValidateConsistency(startEpoch int64, currentCfg *ShardConfig) bool {
	if currentCfg == nil {
		return startEpoch == 0
	}
	return startEpoch == currentCfg.Epoch
}
