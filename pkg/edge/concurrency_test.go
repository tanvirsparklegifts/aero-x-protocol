package edge

import (
	"sync"
	"testing"
)

func TestConcurrentTelemetryUpdatesAndSnapshots(t *testing.T) {
	engine := NewEdgeEngine("agent-concurrent")
	const workers = 4
	const iterations = 500
	var group sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func(worker int) {
			defer group.Done()
			for i := 0; i < iterations; i++ {
				engine.UpdateTelemetry(float64(worker), float64(i), float64(i+1), float64(i+2))
				snapshot := engine.GetCurrentState()
				if snapshot.AgentID != "agent-concurrent" {
					t.Errorf("snapshot AgentID = %q, want agent-concurrent", snapshot.AgentID)
					return
				}
			}
		}(worker)
	}
	group.Wait()
}
