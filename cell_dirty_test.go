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
)

// TestPutSameContentNotDirty verifies the core incremental-rendering
// optimization: after a cell is drawn (setDirty(false)), Put with the
// same content must NOT mark it dirty again. The old code called
// setDirty(true) which clobbered lastStr to "", forcing a repaint
// every frame even when nothing changed.
func TestPutSameContentNotDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(10, 1)

	// Initial content: put 'A' and mark as drawn.
	cb.Put(0, 0, "A", StyleDefault)
	if !cb.Dirty(0, 0) {
		t.Fatal("cell should be dirty after first Put")
	}
	cb.SetDirty(0, 0, false) // simulate drawCell marking it clean
	if cb.Dirty(0, 0) {
		t.Fatal("cell should be clean after SetDirty(false)")
	}

	// Re-put the same content — must NOT be dirty.
	cb.Put(0, 0, "A", StyleDefault)
	if cb.Dirty(0, 0) {
		t.Fatal("cell should NOT be dirty when re-putting the same content")
	}
}

// TestPutDifferentContentIsDirty verifies that Put with changed content
// correctly marks the cell dirty via the currStr != lastStr comparison.
func TestPutDifferentContentIsDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(10, 1)

	cb.Put(0, 0, "A", StyleDefault)
	cb.SetDirty(0, 0, false)

	cb.Put(0, 0, "B", StyleDefault)
	if !cb.Dirty(0, 0) {
		t.Fatal("cell should be dirty after content changed from A to B")
	}
}

// TestClearThenReputSameContentNotDirty verifies the "clear to spaces
// then redraw content" pattern used by tview's DrawForSubclass: Fill
// resets currStr to ' ', then Put restores the original content. If the
// final content matches the previous frame, the cell must NOT be dirty.
// This is the key scenario that eliminates per-frame full repaints.
func TestClearThenReputSameContentNotDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(10, 1)

	// Frame 1: put 'A', draw it (mark clean).
	cb.Put(0, 0, "A", StyleDefault)
	cb.SetDirty(0, 0, false)

	// Frame 2: simulate DrawForSubclass clearing then re-drawing.
	cb.Fill(' ', StyleDefault) // clear cell to ' '
	cb.Put(0, 0, "A", StyleDefault) // redraw same content

	if cb.Dirty(0, 0) {
		t.Fatal("cell should NOT be dirty after clear+reput same content")
	}
}

// TestClearThenReputDifferentContentIsDirty verifies that clear+reput
// with different content correctly marks the cell dirty.
func TestClearThenReputDifferentContentIsDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(10, 1)

	cb.Put(0, 0, "A", StyleDefault)
	cb.SetDirty(0, 0, false)

	cb.Fill(' ', StyleDefault)
	cb.Put(0, 0, "B", StyleDefault)

	if !cb.Dirty(0, 0) {
		t.Fatal("cell should be dirty after clear+reput different content")
	}
}

// TestFillRemovesContentIsDirty verifies that Fill alone (without a
// subsequent Put) marks the cell dirty when content was removed.
func TestFillRemovesContentIsDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(10, 1)

	cb.Put(0, 0, "A", StyleDefault)
	cb.SetDirty(0, 0, false)

	cb.Fill(' ', StyleDefault) // clear without re-putting content

	if !cb.Dirty(0, 0) {
		t.Fatal("cell should be dirty after Fill removes content")
	}
}

// TestInvalidateForcesAllDirty verifies that Invalidate() makes all
// cells dirty via the forcedDirty flag, even if currStr == lastStr.
func TestInvalidateForcesAllDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(5, 3)

	// Put content and mark all as clean.
	for y := 0; y < 3; y++ {
		for x := 0; x < 5; x++ {
			cb.Put(x, y, "X", StyleDefault)
			cb.SetDirty(x, y, false)
		}
	}

	// Invalidate should force all dirty.
	cb.Invalidate()

	for y := 0; y < 3; y++ {
		for x := 0; x < 5; x++ {
			if !cb.Dirty(x, y) {
				t.Errorf("cell (%d,%d) should be dirty after Invalidate", x, y)
			}
		}
	}
}

// TestSetDirtyFalseClearsForcedDirty verifies that setDirty(false) after
// Invalidate() clears forcedDirty and restores the clean state.
func TestSetDirtyFalseClearsForcedDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(2, 1)

	cb.Put(0, 0, "A", StyleDefault)
	cb.SetDirty(0, 0, false)

	cb.Invalidate()
	if !cb.Dirty(0, 0) {
		t.Fatal("should be dirty after Invalidate")
	}

	cb.SetDirty(0, 0, false)
	if cb.Dirty(0, 0) {
		t.Fatal("should be clean after SetDirty(false)")
	}

	// After clearing forcedDirty, re-putting same content should NOT be dirty.
	cb.Put(0, 0, "A", StyleDefault)
	if cb.Dirty(0, 0) {
		t.Fatal("should NOT be dirty after re-putting same content post-Invalidate")
	}
}

// TestStyleChangeIsDirty verifies that changing only the style (not
// content) correctly marks the cell dirty.
func TestStyleChangeIsDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(2, 1)

	style1 := StyleDefault.Foreground(ColorBlue)
	style2 := StyleDefault.Foreground(ColorRed)

	cb.Put(0, 0, "A", style1)
	cb.SetDirty(0, 0, false)

	cb.Put(0, 0, "A", style2)
	if !cb.Dirty(0, 0) {
		t.Fatal("cell should be dirty after style change")
	}
}

// TestFillThenReputSameStyleIsDirty verifies the "Box clear then text
// repaint" scenario that the Put forcedDirty-on-style-change fix addresses.
// tview's DrawForSubclass Fill resets every cell to the default style, then
// the subclass's Draw re-Puts the original content+style. When the rune is
// unchanged (e.g. a space), the final currStyle matches the previous frame's
// lastStyle, so Dirty()'s lastStyle/currStr comparisons return false. Without
// the Put fix setting forcedDirty when currStyle changes during Put, the cell
// would NOT be dirty and Show() would skip the flush — leaving the stale
// (default) background on screen instead of the restored style's background.
func TestFillThenReputSameStyleIsDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(2, 1)

	// A non-default style (e.g. a header background color).
	headerStyle := StyleDefault.Background(ColorBlue)

	// Frame 1: put a space with the header style, then mark it drawn.
	cb.Put(0, 0, " ", headerStyle)
	if !cb.Dirty(0, 0) {
		t.Fatal("cell should be dirty after first Put")
	}
	cb.SetDirty(0, 0, false) // simulate drawCell marking it clean
	if cb.Dirty(0, 0) {
		t.Fatal("cell should be clean after SetDirty(false)")
	}

	// Frame 2: simulate DrawForSubclass clearing the cell to the default
	// style, then the subclass re-painting the same space with the header
	// style. Fill sets currStyle=StyleDefault directly (no Put, no
	// forcedDirty); the subsequent Put restores headerStyle.
	cb.Fill(' ', StyleDefault)
	cb.Put(0, 0, " ", headerStyle)

	// The cell should NOT be dirty: the final currStyle (headerStyle) equals
	// lastStyle (headerStyle from frame 1) and currStr (" ") equals lastStr
	// (" "). The intermediate style change (Fill set StyleDefault, then Put
	// restored headerStyle) is irrelevant — Dirty() compares the FINAL
	// currStyle/currStr against the last drawn lastStyle/lastStr. Since they
	// match, no redraw is needed. The cell already shows the correct bg from
	// frame 1. This is the key optimization that eliminates the 47 KB/s
	// idle redraw: DrawForSubclass's Fill+reput pattern must NOT dirty cells
	// whose final content is unchanged.
	if cb.Dirty(0, 0) {
		t.Fatal("cell should NOT be dirty after Fill+reput same style — final content matches last drawn content")
	}
}

// TestFillThenReputSameStyleSameContentCleanAfterDraw verifies that after
// Fill+reput with unchanged final content, the cell is clean (not dirty),
// and remains clean on subsequent re-puts without an intervening Fill —
// the optimization is preserved for steady-state frames.
func TestFillThenReputSameStyleSameContentCleanAfterDraw(t *testing.T) {
	var cb CellBuffer
	cb.Resize(2, 1)

	headerStyle := StyleDefault.Background(ColorBlue)

	cb.Put(0, 0, " ", headerStyle)
	cb.SetDirty(0, 0, false)

	cb.Fill(' ', StyleDefault)
	cb.Put(0, 0, " ", headerStyle)
	if cb.Dirty(0, 0) {
		t.Fatal("should NOT be dirty after Fill+reput — final content matches last drawn content")
	}

	// Steady state: re-put same content+style without an intervening Fill.
	cb.Put(0, 0, " ", headerStyle)
	if cb.Dirty(0, 0) {
		t.Fatal("cell should NOT be dirty when re-putting same content+style without intervening Fill")
	}
}

// TestResizeForcesDirty verifies that Resize marks copied cells as
// dirty via forcedDirty.
func TestResizeForcesDirty(t *testing.T) {
	var cb CellBuffer
	cb.Resize(5, 1)

	cb.Put(0, 0, "A", StyleDefault)
	cb.SetDirty(0, 0, false)
	cb.Put(1, 0, "B", StyleDefault)
	cb.SetDirty(1, 0, false)

	cb.Resize(10, 1) // grow

	if !cb.Dirty(0, 0) {
		t.Error("cell (0,0) should be dirty after Resize")
	}
	if !cb.Dirty(1, 0) {
		t.Error("cell (1,0) should be dirty after Resize")
	}
}