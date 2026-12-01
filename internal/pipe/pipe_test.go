package pipe

import (
	"bytes"
	"sync"
	"testing"
	"time"
)

func TestWriterBatchesByInterval(t *testing.T) {
	var (
		mu     sync.Mutex
		chunks [][]byte
	)
	writer := New(func(data []byte) {
		mu.Lock()
		chunks = append(chunks, append([]byte(nil), data...))
		mu.Unlock()
	}, Options{Interval: 5 * time.Millisecond})
	defer writer.Close()

	writer.Write([]byte("hel"))
	writer.Write([]byte("lo"))

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		joined := bytes.Join(chunks, nil)
		mu.Unlock()
		if string(joined) == "hello" {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("output = %q, want hello", bytes.Join(chunks, nil))
}

func TestWriterFlushesOnMaxBatch(t *testing.T) {
	emitted := make(chan int, 4)
	writer := New(func(data []byte) {
		emitted <- len(data)
	}, Options{Interval: time.Hour, MaxBatch: 8})
	defer writer.Close()

	writer.Write([]byte("12345678"))

	select {
	case size := <-emitted:
		if size != 8 {
			t.Errorf("batch = %d bytes, want 8", size)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("batch was not flushed at the size threshold")
	}
}

func TestWriterBackpressureBlocksUntilAck(t *testing.T) {
	emitted := make(chan int, 4)
	writer := New(func(data []byte) {
		emitted <- len(data)
	}, Options{Interval: 5 * time.Millisecond, MaxBatch: 4, MaxPending: 4})
	defer writer.Close()

	writer.Write([]byte("abcd"))
	select {
	case <-emitted:
	case <-time.After(2 * time.Second):
		t.Fatal("first batch was not emitted")
	}

	blocked := make(chan struct{})
	go func() {
		writer.Write([]byte("efgh"))
		close(blocked)
	}()

	select {
	case <-blocked:
		t.Fatal("Write did not block while bytes were unacknowledged")
	case <-time.After(100 * time.Millisecond):
	}

	writer.Ack(4)
	select {
	case <-blocked:
	case <-time.After(2 * time.Second):
		t.Fatal("Write stayed blocked after ack")
	}
}

func TestAckReducesPending(t *testing.T) {
	writer := New(func([]byte) {}, Options{Interval: time.Hour})
	defer writer.Close()

	writer.Write([]byte("abcd"))
	if got := writer.Pending(); got != 4 {
		t.Fatalf("pending = %d, want 4", got)
	}
	writer.Ack(4)
	if got := writer.Pending(); got != 0 {
		t.Fatalf("pending after ack = %d, want 0", got)
	}
	writer.Ack(10) // over-ack clamps at zero
	if got := writer.Pending(); got != 0 {
		t.Errorf("pending after over-ack = %d, want 0", got)
	}
}

func TestCloseFlushesAndUnblocks(t *testing.T) {
	emitted := make(chan string, 1)
	writer := New(func(data []byte) {
		emitted <- string(data)
	}, Options{Interval: time.Hour})

	writer.Write([]byte("tail"))
	writer.Close()

	select {
	case got := <-emitted:
		if got != "tail" {
			t.Errorf("flushed %q, want tail", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not flush buffered output")
	}

	// A second Close is a no-op and a Write after Close is dropped.
	writer.Close()
	writer.Write([]byte("ignored"))
}

func TestWriteAfterCloseReturnsWhileBlocked(t *testing.T) {
	writer := New(func([]byte) {}, Options{Interval: time.Hour, MaxPending: 1})

	writer.Write([]byte("ab"))
	done := make(chan struct{})
	go func() {
		writer.Write([]byte("cd"))
		close(done)
	}()

	time.Sleep(20 * time.Millisecond)
	writer.Close()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("blocked Write did not return after Close")
	}
}
