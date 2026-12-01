// Package pipe batches terminal output and applies backpressure.
//
// The pseudo-terminal reader writes here; a flusher coalesces chunks into at
// most MaxBatch bytes and emits them at most once per Interval. Emitted bytes
// stay pending until the view acknowledges them, so a slow webview blocks the
// reader and the kernel's PTY buffer throttles the program instead of memory
// growing without bound.
package pipe

import (
	"sync"
	"time"
)

const (
	DefaultInterval   = 8 * time.Millisecond
	DefaultMaxBatch   = 64 * 1024
	DefaultMaxPending = 8 * 1024 * 1024
)

// Options tune a Writer; zero values take the defaults.
type Options struct {
	Interval   time.Duration
	MaxBatch   int
	MaxPending int
}

// Writer batches and emits terminal output. It is safe for one reader and any
// number of acknowledgements.
type Writer struct {
	emit       func([]byte)
	interval   time.Duration
	maxBatch   int
	maxPending int

	mu      sync.Mutex
	cond    *sync.Cond
	buf     []byte
	pending int
	closed  bool

	wake chan struct{}
	stop chan struct{}
	done chan struct{}
}

// New starts a writer that emits batches through emit.
func New(emit func([]byte), opts Options) *Writer {
	if opts.Interval <= 0 {
		opts.Interval = DefaultInterval
	}
	if opts.MaxBatch <= 0 {
		opts.MaxBatch = DefaultMaxBatch
	}
	if opts.MaxPending <= 0 {
		opts.MaxPending = DefaultMaxPending
	}

	w := &Writer{
		emit:       emit,
		interval:   opts.Interval,
		maxBatch:   opts.MaxBatch,
		maxPending: opts.MaxPending,
		wake:       make(chan struct{}, 1),
		stop:       make(chan struct{}),
		done:       make(chan struct{}),
	}
	w.cond = sync.NewCond(&w.mu)
	go w.run()
	return w
}

// Write queues chunk, blocking while too many emitted bytes are unacknowledged.
func (w *Writer) Write(chunk []byte) {
	if len(chunk) == 0 {
		return
	}

	w.mu.Lock()
	for !w.closed && w.pending >= w.maxPending {
		w.cond.Wait()
	}
	if w.closed {
		w.mu.Unlock()
		return
	}
	w.pending += len(chunk)
	w.buf = append(w.buf, chunk...)
	full := len(w.buf) >= w.maxBatch
	w.mu.Unlock()

	if full {
		select {
		case w.wake <- struct{}{}:
		default:
		}
	}
}

// Ack releases n emitted bytes, letting the reader resume.
func (w *Writer) Ack(n int) {
	if n <= 0 {
		return
	}
	w.mu.Lock()
	w.pending -= n
	if w.pending < 0 {
		w.pending = 0
	}
	w.cond.Broadcast()
	w.mu.Unlock()
}

// Pending reports the unacknowledged byte count.
func (w *Writer) Pending() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pending
}

// Close flushes any buffered output and stops the writer. Writes after Close
// are dropped and blocked writers return.
func (w *Writer) Close() {
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return
	}
	w.closed = true
	w.cond.Broadcast()
	w.mu.Unlock()

	close(w.stop)
	<-w.done
}

func (w *Writer) run() {
	defer close(w.done)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-w.wake:
			w.flush()
		case <-ticker.C:
			w.flush()
		case <-w.stop:
			w.flush()
			return
		}
	}
}

func (w *Writer) flush() {
	w.mu.Lock()
	if len(w.buf) == 0 {
		w.mu.Unlock()
		return
	}
	data := w.buf
	w.buf = nil
	w.mu.Unlock()

	w.emit(data)
}
