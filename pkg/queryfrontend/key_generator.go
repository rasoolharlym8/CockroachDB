package queryfrontend

import (
	"fmt"
	"hash/fnv"
	"sync"
)

// TopologyAwareKeyGenerator generates cache keys that include shard assignment epoch information
type TopologyAwareKeyGenerator struct {
	mu         sync.RWMutex
	epoch      int64
	routingHash string
}

// NewTopologyAwareKeyGenerator creates a new key generator with initial routing state
func NewTopologyAwareKeyGenerator(initialEpoch int64, initialRoutingHash string) *TopologyAwareKeyGenerator {
	return &TopologyAwareKeyGenerator{
		epoch:      initialEpoch,
		routingHash: initialRoutingHash,
	}
}

// UpdateRoutingState updates the routing table state used for key generation
func (g *TopologyAwareKeyGenerator) UpdateRoutingState(epoch int64, routingHash string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.epoch = epoch
	g.routingHash = routingHash
}

// GenerateKey creates a cache key that includes tenant ID, shard epoch, and routing hash
func (g *TopologyAwareKeyGenerator) GenerateKey(req Request, tenantID string) string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Compute request hash using fnv
	h := fnv.New64()
	h.Write([]byte(req.String()))
	requestHash := fmt.Sprintf("%x", h.Sum64())

	return fmt.Sprintf("%s:%d:%s:%s", tenantID, g.epoch, g.routingHash, requestHash)
}

// ValidateWriteBack checks if the current routing state matches the state when the query was executed
func (g *TopologyAwareKeyGenerator) ValidateWriteBack(epoch int64, routingHash string) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.epoch == epoch && g.routingHash == routingHash
}
package queryfrontend

import (
	"fmt"
	"hash/fnv"
	"sync"
)

// TopologyAwareKeyGenerator generates cache keys that include shard assignment epoch information
type TopologyAwareKeyGenerator struct {
	mu         sync.RWMutex
	epoch      int64
	routingHash string
}

// NewTopologyAwareKeyGenerator creates a new key generator with initial routing state
func NewTopologyAwareKeyGenerator(initialEpoch int64, initialRoutingHash string) *TopologyAwareKeyGenerator {
	return &TopologyAwareKeyGenerator{
		epoch:      initialEpoch,
		routingHash: initialRoutingHash,
	}
}

// UpdateRoutingState updates the routing table state used for key generation
func (g *TopologyAwareKeyGenerator) UpdateRoutingState(epoch int64, routingHash string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.epoch = epoch
	g.routingHash = routingHash
}

// GenerateKey creates a cache key that includes tenant ID, shard epoch, and routing hash
func (g *TopologyAwareKeyGenerator) GenerateKey(req Request, tenantID string) string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Compute request hash using fnv
	h := fnv.New64()
	h.Write([]byte(req.String()))
	requestHash := fmt.Sprintf("%x", h.Sum64())

	return fmt.Sprintf("%s:%d:%s:%s", tenantID, g.epoch, g.routingHash, requestHash)
}

// ValidateWriteBack checks if the current routing state matches the state when the query was executed
func (g *TopologyAwareKeyGenerator) ValidateWriteBack(epoch int64, routingHash string) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.epoch == epoch && g.routingHash == routingHash
}
