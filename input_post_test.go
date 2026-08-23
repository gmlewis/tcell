// Copyright 2026 The TCell Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the license at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package tcell

import (
	"testing"
	"time"
)

// TestPostDeliversEvent verifies that post() delivers an event to the
// event channel when there is space.
func TestPostDeliversEvent(t *testing.T) {
	evch := make(chan Event, 10)
	quit := make(chan struct{})
	ip := NewInputProcessorWithQuit(evch, quit).(*inputProcessor)

	ip.post(NewEventKey(KeyRune, 'A', ModNone))

	select {
	case ev := <-evch:
		if ke, ok := ev.(*EventKey); !ok || ke.Rune() != 'A' {
			t.Errorf("got %v, want EventKey rune=A", ev)
		}
	default:
		t.Fatal("event was not delivered")
	}
}

// TestPostDropsOnFullQueue verifies that post() does NOT block when the
// event queue is full. Instead, the event is dropped (default case).
// This is the key deadlock-prevention fix: the old code did an
// unguarded `ip.evch <- ev` which would block forever if the consumer
// stopped draining the queue.
func TestPostDropsOnFullQueue(t *testing.T) {
	evch := make(chan Event, 2) // tiny buffer
	quit := make(chan struct{})
	ip := NewInputProcessorWithQuit(evch, quit).(*inputProcessor)

	// Fill the queue.
	ip.post(NewEventKey(KeyRune, 'A', ModNone))
	ip.post(NewEventKey(KeyRune, 'B', ModNone))

	// Queue is now full. This post must NOT block — it should drop.
	done := make(chan struct{})
	go func() {
		ip.post(NewEventKey(KeyRune, 'C', ModNone)) // would block with old code
		close(done)
	}()

	select {
	case <-done:
		// Good: post returned (event dropped).
	case <-time.After(500 * time.Millisecond):
		t.Fatal("post() blocked on full queue — should have dropped the event")
	}
}

// TestPostExitsOnQuit verifies that post() exits via the quit channel
// when the event queue is full and quit is closed. This ensures that
// Fini/disengage can shut down cleanly even when the event pipeline
// is stalled.
func TestPostExitsOnQuit(t *testing.T) {
	evch := make(chan Event, 1)
	quit := make(chan struct{})
	ip := NewInputProcessorWithQuit(evch, quit).(*inputProcessor)

	// Fill the queue.
	ip.post(NewEventKey(KeyRune, 'A', ModNone))

	// Now post should select on quit since the queue is full.
	done := make(chan struct{})
	go func() {
		ip.post(NewEventKey(KeyRune, 'B', ModNone))
		close(done)
	}()

	// Give the goroutine time to park on the select.
	time.Sleep(50 * time.Millisecond)

	// Close quit — post should exit.
	close(quit)

	select {
	case <-done:
		// Good: post exited via quit.
	case <-time.After(500 * time.Millisecond):
		t.Fatal("post() did not exit after quit was closed")
	}
}

// TestNewInputProcessorBackwardCompat verifies that the original
// NewInputProcessor (without quit) still works and does not panic
// when post is called. It falls back to a blocking send (no quit
// guard), preserving backward compatibility for external callers.
func TestNewInputProcessorBackwardCompat(t *testing.T) {
	evch := make(chan Event, 5)
	ip := NewInputProcessor(evch).(*inputProcessor)

	ip.post(NewEventKey(KeyRune, 'X', ModNone))

	select {
	case ev := <-evch:
		if ke, ok := ev.(*EventKey); !ok || ke.Rune() != 'X' {
			t.Errorf("got %v, want EventKey rune=X", ev)
		}
	default:
		t.Fatal("event was not delivered")
	}
}