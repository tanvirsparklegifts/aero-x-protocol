package nexus

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentPublishPreservesEveryAcceptedPacket(t *testing.T) {
	const workers = 4
	const perWorker = 100
	fabric := NewNexusFabricWithCapacity(workers * perWorker)
	var accepted atomic.Int64
	var publishers sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		publishers.Add(1)
		go func(worker int) {
			defer publishers.Done()
			for item := 0; item < perWorker; item++ {
				if fabric.Publish(packet(fmt.Sprintf("%d-%d", worker, item), BestEffort)) {
					accepted.Add(1)
				}
			}
		}(worker)
	}
	publishers.Wait()

	if got, want := accepted.Load(), int64(workers*perWorker); got != want {
		t.Fatalf("accepted packets = %d, want %d", got, want)
	}

	seen := make(map[string]struct{}, workers*perWorker)
	for {
		item, ok := fabric.popNext()
		if !ok {
			break
		}
		if _, duplicate := seen[item.Payload.AgentID]; duplicate {
			t.Fatalf("duplicate packet dispatched: %s", item.Payload.AgentID)
		}
		seen[item.Payload.AgentID] = struct{}{}
	}
	if got, want := len(seen), workers*perWorker; got != want {
		t.Fatalf("dispatched packets = %d, want %d", got, want)
	}
}
