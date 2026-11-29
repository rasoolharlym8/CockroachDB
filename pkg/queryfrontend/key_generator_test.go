package queryfrontend

import (
	"testing"
)

func TestCacheKeyUniquenessAcrossEpochs(t *testing.T) {
	g := NewTopologyAwareKeyGenerator(1, "abc123")
	req := Request{"test query"}
	
	key1 := g.GenerateKey(req, "tenant1")
	g.UpdateRoutingState(2, "def456")
	key2 := g.GenerateKey(req, "tenant1")
	
	if key1 == key2 {
		t.Fatalf("Cache keys should differ across epochs: %s vs %s", key1, key2)
	}
}

func TestStaleCacheWriteValidation(t *testing.T) {
	g := NewTopologyAwareKeyGenerator(1, "abc123")
	
	// Simulate a query executed under epoch 1
	valid := g.ValidateWriteBack(1, "abc123")
	if !valid {
		t.Fatal("Validation failed for valid epoch/routing hash")
	}
	
	// Simulate a mid-flight rebalance with new epoch
	g.UpdateRoutingState(2, "def456")
	valid = g.ValidateWriteBack(1, "abc123")
	if valid {
		t.Fatal("Validation should fail for stale epoch/routing hash")
	}
}
package queryfrontend

import (
	"testing"
)

func TestCacheKeyUniquenessAcrossEpochs(t *testing.T) {
	g := NewTopologyAwareKeyGenerator(1, "abc123")
	req := Request{"test query"}
	
	key1 := g.GenerateKey(req, "tenant1")
	g.UpdateRoutingState(2, "def456")
	key2 := g.GenerateKey(req, "tenant1")
	
	if key1 == key2 {
		t.Fatalf("Cache keys should differ across epochs: %s vs %s", key1, key2)
	}
}

func TestStaleCacheWriteValidation(t *testing.T) {
	g := NewTopologyAwareKeyGenerator(1, "abc123")
	
	// Simulate a query executed under epoch 1
	valid := g.ValidateWriteBack(1, "abc123")
	if !valid {
		t.Fatal("Validation failed for valid epoch/routing hash")
	}
	
	// Simulate a mid-flight rebalance with new epoch
	g.UpdateRoutingState(2, "def456")
	valid = g.ValidateWriteBack(1, "abc123")
	if valid {
		t.Fatal("Validation should fail for stale epoch/routing hash")
	}
}
