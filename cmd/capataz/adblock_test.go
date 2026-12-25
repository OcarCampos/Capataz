package main

import (
	"context"
	"testing"
	"time"
)

func TestAdblockCloseCancelsInFlightAndIsIdempotent(t *testing.T) {
	c := newAdblockController()
	ready := c.ReadyChan()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.mu.Lock()
	c.cancel = cancel
	c.mu.Unlock()

	c.Close()

	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("Close did not close the ready channel")
	}
	select {
	case <-ctx.Done():
	default:
		t.Fatal("Close did not cancel the in-flight context")
	}

	c.Close()

	c.mu.Lock()
	noCancel := c.cancel == nil
	c.mu.Unlock()
	if !noCancel {
		t.Fatal("second Close left a cancel func behind")
	}
	select {
	case <-ready:
	default:
		t.Fatal("second Close disturbed the closed ready channel")
	}
	if c.Pending(&serviceEntry{}, true) {
		t.Fatal("Pending should be false after Close")
	}
}

func TestMarkTimedOutOnlyCurrentChannel(t *testing.T) {
	c := newAdblockController()
	oldReady := c.ReadyChan()
	newReady := make(chan struct{})
	c.mu.Lock()
	c.ready = newReady
	c.mu.Unlock()

	c.MarkTimedOut(oldReady)
	if c.timedOut.Load() {
		t.Fatal("stale ready channel marked the current run timed out")
	}
	c.MarkTimedOut(newReady)
	if !c.timedOut.Load() {
		t.Fatal("current ready channel did not mark timeout")
	}
}

func TestCompileChunkEmptyArrayIsNotPruned(t *testing.T) {
	rules, kept, pruned := compileChunk("empty", "[]")
	if pruned || len(rules) != 0 || len(kept) != 0 {
		t.Fatalf("compileChunk([]) = (%d rules, %d kept, pruned=%v), want empty and not pruned", len(rules), len(kept), pruned)
	}
}
