package queryfrontend

import (
	"sync"
	"testing"
)

func TestCacheKeysDifferByShardConfig(t *testing.T) {
	req := Request{Query: "up", Start: 1000, End: 2000, Step: 15, TenantID: "tenant-A", Hash: "abc"}
	cfgOld := &ShardConfig{TenantID: "tenant-A", Epoch: 1, RoutingHash: "old"}
	cfgNew := &ShardConfig{TenantID: "tenant-A", Epoch: 2, RoutingHash: "new"}
	if GenerateKey(req, cfgOld) == GenerateKey(req, cfgNew) {
		t.Error("keys should differ when shard config changes")
	}
}

func TestCacheKeysSameForSameConfig(t *testing.T) {
	req := Request{Query: "up", Start: 1000, End: 2000, Step: 15, TenantID: "t", Hash: "x"}
	cfg := &ShardConfig{TenantID: "t", Epoch: 1, RoutingHash: "h"}
	if GenerateKey(req, cfg) != GenerateKey(req, cfg) {
		t.Error("keys should match for same config")
	}
}

func TestValidateConsistency(t *testing.T) {
	cfg := &ShardConfig{Epoch: 5}
	if !ValidateConsistency(5, cfg) {
		t.Error("should be consistent when epochs match")
	}
	if ValidateConsistency(4, cfg) {
		t.Error("should be inconsistent when epochs differ")
	}
}

func TestShardStateManagerConcurrent(t *testing.T) {
	mgr := NewShardStateManager()
	mgr.UpdateShardConfig(&ShardConfig{TenantID: "x", Epoch: 1})
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _ = mgr.GetShardConfig("x") }()
		go func() { defer wg.Done(); mgr.UpdateShardConfig(&ShardConfig{TenantID: "x", Epoch: 2}) }()
	}
	wg.Wait()
}
