package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

// ConnectionTracker uses atomic operations for lock-free counting.
type ConnectionTracker struct {
	active  atomic.Int64
	total   atomic.Int64
}

func (t *ConnectionTracker) Connect() {
	t.active.Add(1)
	t.total.Add(1)
}

func (t *ConnectionTracker) Disconnect() {
	t.active.Add(-1)
}

func (t *ConnectionTracker) Stats() (active, total int64) {
	return t.active.Load(), t.total.Load()
}

func main() {
	tracker := &ConnectionTracker{}

	// Simulate connections arriving
	for i := 0; i < 100; i++ {
		go func(id int) {
			tracker.Connect()
			// Simulate work (50-200ms)
			time.Sleep(time.Duration(50+id) * time.Millisecond)
			tracker.Disconnect()
		}(i)
	}

	// Print stats every 50ms
	for i := 0; i < 10; i++ {
		time.Sleep(50 * time.Millisecond)
		active, total := tracker.Stats()
		fmt.Printf("Active: %3d | Total: %3d\n", active, total)
	}

	// Wait for all to finish
	time.Sleep(300 * time.Millisecond)
	active, total := tracker.Stats()
	fmt.Printf("\nFinal — Active: %d | Total: %d\n", active, total)
}
