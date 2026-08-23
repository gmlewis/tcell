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
	"strings"
	"testing"
)

// TestEnableMouseWithoutTerminfoKmous verifies that enableMouse emits the
// SGR-1006 enable escape sequences even when the terminfo has no kmous
// entry (t.mouse is empty). The tmux-256color terminfo lacks kmous, so
// t.mouse is empty and the old `if len(t.mouse) != 0` guard made
// enableMouse a no-op — mouse tracking was never enabled and mouse
// clicks on the menu bar were silently ignored.
func TestEnableMouseWithoutTerminfoKmous(t *testing.T) {
	ts := newTestScreen(t, 80, 25)
	// Simulate a terminfo without kmous (like tmux-256color).
	ts.mouse = nil

	ts.tty.(*mockTty).buf.Reset()
	ts.enableMouse(MouseButtonEvents | MouseDragEvents | MouseMotionEvents)

	out := ts.tty.(*mockTty).buf.String()
	// Must enable basic mouse tracking (?1000h), drag (?1002h),
	// motion (?1003h), and SGR-1006 (?1006h).
	for _, want := range []string{"\x1b[?1000h", "\x1b[?1002h", "\x1b[?1003h", "\x1b[?1006h"} {
		if !strings.Contains(out, want) {
			t.Errorf("enableMouse output missing %q; got %q", want, out)
		}
	}
}