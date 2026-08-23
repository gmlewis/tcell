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
	"bytes"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2/terminfo"
)

// mockTty captures all writes to an internal buffer for offline testing of
// tScreen draw/showCursor behavior without a real terminal.
type mockTty struct {
	buf bytes.Buffer
}

func (m *mockTty) Start() error                       { return nil }
func (m *mockTty) Stop() error                        { return nil }
func (m *mockTty) Drain() error                       { return nil }
func (m *mockTty) NotifyResize(cb func())             {}
func (m *mockTty) WindowSize() (WindowSize, error)    { return WindowSize{Width: 80, Height: 25}, nil }
func (m *mockTty) Read(p []byte) (int, error)         { return 0, nil }
func (m *mockTty) Write(p []byte) (int, error)        { return m.buf.Write(p) }
func (m *mockTty) Close() error                       { return nil }

// newTestScreen creates a tScreen with a mock tty and a minimal terminfo
// suitable for testing the draw/showCursor cycle without a real terminal.
// It does NOT call Init/engage — fields are set up manually.
func newTestScreen(t *testing.T, w, h int) *tScreen {
	t.Helper()
	ti := &terminfo.Terminfo{
		Name:       "test",
		Columns:    w,
		Lines:      h,
		Colors:     256,
		SetCursor:  "\x1b[%i%p1%d;%p2%dH",
		ShowCursor: "\x1b[?25h",
		HideCursor: "\x1b[?25l",
		AttrOff:    "\x1b[0m",
		Clear:      "\x1b[2J",
		AutoMargin: true,
	}
	tty := &mockTty{}
	ts := &tScreen{
		ti:   ti,
		tty:  tty,
		w:    w,
		h:    h,
	}
	ts.cells.Resize(w, h)
	// Fill all cells with spaces so they start clean.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ts.cells.Put(x, y, " ", StyleDefault)
			ts.cells.SetDirty(x, y, false)
		}
	}
	return ts
}

// TestShowCursorRepositionsAfterDrawCell reproduces the hardware-cursor-jump
// bug: after an async redraw that dirties a few cells (e.g. the "Announced:
// X seconds ago" line updating), drawCell moves the terminal cursor to the
// last dirty cell. The cursorUnchanged optimization in showCursor() then
// skips emitting TGoto(cursorx, cursory), so the hardware cursor stays at
// the last dirty cell instead of returning to the focused widget position.
//
// urwid always positions the cursor at the focused widget (or hides it);
// the Go port must match. This test verifies that showCursor emits
// TGoto(cursorx, cursory) on every draw, even when the desired cursor
// position has not changed since the previous frame.
func TestShowCursorRepositionsAfterDrawCell(t *testing.T) {
	ts := newTestScreen(t, 80, 25)
	cursorX, cursorY := 10, 5

	// Frame 1: set cursor at (10,5), draw with all cells clean.
	// showCursor should emit TGoto(10,5) + ShowCursor.
	ts.cursorx = cursorX
	ts.cursory = cursorY
	ts.tty.(*mockTty).buf.Reset()
	ts.draw()
	out1 := ts.tty.(*mockTty).buf.String()
	if !strings.Contains(out1, "\x1b[6;11H") {
		t.Fatalf("frame 1: expected TGoto(10,5) in output, got %q", out1)
	}

	// Frame 2: same cursor position, but dirty a cell far away (e.g. (30,20)).
	// drawCell will emit TGoto(30,20) to write that cell, moving the terminal
	// cursor to (30,20). showCursor MUST re-emit TGoto(10,5) to bring the
	// hardware cursor back to the focused widget position.
	ts.cells.Put(30, 20, "X", StyleDefault) // marks (30,20) dirty
	ts.tty.(*mockTty).buf.Reset()
	ts.draw()
	out2 := ts.tty.(*mockTty).buf.String()

	// The output must contain TGoto(10,5) AFTER the cell write at (30,20).
	// Before the fix, showCursor skips TGoto when cursorUnchanged, so the
	// hardware cursor stays at (30,20) — the last dirty cell.
	tgotoCursor := "\x1b[6;11H" // TGoto(10,5) = ESC[6;11H (1-based row;col)
	if !strings.Contains(out2, tgotoCursor) {
		t.Fatalf("frame 2: expected TGoto(10,5)=%q in output to reposition "+
			"cursor after drawCell moved it to (30,20); got %q",
			tgotoCursor, out2)
	}

	// Verify TGoto(10,5) comes AFTER the cell write at (30,20), not before.
	// (It should be near the end of the output, after all drawCell calls.)
	cellWritePos := strings.Index(out2, "X")
	cursorGotoPos := strings.Index(out2, tgotoCursor)
	if cellWritePos >= 0 && cursorGotoPos >= 0 && cursorGotoPos < cellWritePos {
		t.Fatalf("frame 2: TGoto(10,5) at pos %d comes before cell write 'X' "+
			"at pos %d — cursor reposition must come AFTER drawCell",
			cursorGotoPos, cellWritePos)
	}
}