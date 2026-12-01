// Package cursorlock removes DECSCUSR (CSI Ps SP q) sequences from terminal
// output while cursor locking is on.
//
// xterm.js applies DECSCUSR to a private cursor state that the public options
// cannot override, so the sequence is filtered before it reaches the terminal
// instead. Everything else passes through untouched, and the filter carries a
// partial sequence across chunk boundaries.
package cursorlock

import (
	"bytes"
	"sync"
)

// maxSequence bounds how many bytes a pending escape sequence may hold before
// it is flushed as ordinary output.
const maxSequence = 64

const (
	stateText = iota
	stateEscape
	stateCSI
)

// Filter is a streaming DECSCUSR filter. Writes may split sequences.
type Filter struct {
	mu     sync.Mutex
	locked bool

	state   int
	pending []byte
}

// New returns a filter that drops DECSCUSR sequences when locked is true.
func New(locked bool) *Filter {
	return &Filter{locked: locked}
}

// SetLocked turns filtering on or off. Sequences already buffered are handled
// with the new setting.
func (f *Filter) SetLocked(locked bool) {
	f.mu.Lock()
	f.locked = locked
	f.mu.Unlock()
}

// Locked reports the current setting.
func (f *Filter) Locked() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.locked
}

// Write filters chunk and returns the bytes to forward. The returned slice is
// freshly allocated, so callers may keep it after Write returns.
func (f *Filter) Write(chunk []byte) []byte {
	f.mu.Lock()
	defer f.mu.Unlock()

	out := make([]byte, 0, len(chunk))
	for _, b := range chunk {
		switch f.state {
		case stateText:
			if b == 0x1b {
				f.state = stateEscape
				f.pending = append(f.pending[:0], b)
				continue
			}
			out = append(out, b)

		case stateEscape:
			f.pending = append(f.pending, b)
			if b == '[' {
				f.state = stateCSI
				continue
			}
			// Not a CSI: emit the ESC and its follower as-is.
			out = append(out, f.pending...)
			f.reset()

		case stateCSI:
			f.pending = append(f.pending, b)
			switch {
			case b >= 0x40 && b <= 0x7e:
				if !(f.locked && isDECSCUSR(f.pending)) {
					out = append(out, f.pending...)
				}
				f.reset()
			case len(f.pending) >= maxSequence:
				out = append(out, f.pending...)
				f.reset()
			}
		}
	}
	return out
}

func (f *Filter) reset() {
	f.state = stateText
	f.pending = f.pending[:0]
}

// isDECSCUSR reports whether seq is CSI ... SP q, the set-cursor-style
// sequence. The space intermediate is what distinguishes it from other
// sequences that end in q.
func isDECSCUSR(seq []byte) bool {
	return len(seq) >= 4 && bytes.HasPrefix(seq, []byte("\x1b[")) && seq[len(seq)-2] == ' ' && seq[len(seq)-1] == 'q'
}
