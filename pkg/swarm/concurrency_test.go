package swarm

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"aero-x-protocol/pkg/edge"
)

func TestConcurrentRegistryOperations(t *testing.T) {
	registry := NewSwarmRegistry(time.Hour)
	const workers = 8
	const updates = 100
	var group sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func(worker int) {
			defer group.Done()
			for update := 0; update < updates; update++ {
				id := fmt.Sprintf("agent-%d-%d", worker, update)
				registry.RegisterOrUpdateAgent(edge.TelemetryData{
					AgentID: id, Timestamp: time.Now(),
				})
				if err := registry.CoordinateTask(context.Background(), "concurrency-test"); err != nil {
					t.Errorf("CoordinateTask() returned unexpected error: %v", err)
				}
				registry.PruneStaleAgents()
			}
		}(worker)
	}
	group.Wait()

	if err := registry.CoordinateTask(context.Background(), "final-check"); err != nil {
		t.Fatalf("registry should retain active agents after concurrent operations: %v", err)
	}
}
