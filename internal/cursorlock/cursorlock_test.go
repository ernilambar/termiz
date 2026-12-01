package cursorlock

import (
	"bytes"
	"testing"
)

func TestLockedDropsDECSCUSR(t *testing.T) {
	filter := New(true)

	got := filter.Write([]byte("a\x1b[5 qb"))
	if want := []byte("ab"); !bytes.Equal(got, want) {
		t.Errorf("Write = %q, want %q", got, want)
	}
}

func TestUnlockedKeepsDECSCUSR(t *testing.T) {
	filter := New(false)

	in := []byte("a\x1b[2 qb")
	if got := filter.Write(in); !bytes.Equal(got, in) {
		t.Errorf("Write = %q, want %q", got, in)
	}
}

func TestSequenceSplitAcrossChunks(t *testing.T) {
	filter := New(true)

	var got []byte
	for _, chunk := range []string{"a\x1b", "[5", " ", "qb"} {
		got = append(got, filter.Write([]byte(chunk))...)
	}
	if want := []byte("ab"); !bytes.Equal(got, want) {
		t.Errorf("Write = %q, want %q", got, want)
	}
}

func TestOtherCSISequencesPassThrough(t *testing.T) {
	filter := New(true)

	cases := []string{
		"\x1b[1;31m",
		"\x1b[0m",
		"\x1b[?25l",
		"\x1b[?1049h",
		"\x1b[2J",
	}
	for _, sequence := range cases {
		if got := filter.Write([]byte(sequence)); string(got) != sequence {
			t.Errorf("Write(%q) = %q, want it unchanged", sequence, got)
		}
	}
}

func TestNonCSIEscapePassesThrough(t *testing.T) {
	filter := New(true)

	in := []byte("\x1b7text\x1b8")
	if got := filter.Write(in); !bytes.Equal(got, in) {
		t.Errorf("Write = %q, want %q", got, in)
	}
}

func TestTextContainingQIsUntouched(t *testing.T) {
	filter := New(true)

	in := []byte("query q [q]")
	if got := filter.Write(in); !bytes.Equal(got, in) {
		t.Errorf("Write = %q, want %q", got, in)
	}
}

func TestTrailingEscapeIsCarried(t *testing.T) {
	filter := New(true)

	if got := filter.Write([]byte("x\x1b")); !bytes.Equal(got, []byte("x")) {
		t.Errorf("first chunk = %q, want %q", got, "x")
	}
	if got := filter.Write([]byte("[1 q")); len(got) != 0 {
		t.Errorf("second chunk = %q, want it dropped", got)
	}
	if got := filter.Write([]byte("y")); string(got) != "y" {
		t.Errorf("third chunk = %q, want y", got)
	}
}

func TestSetLocked(t *testing.T) {
	filter := New(false)

	sequence := []byte("\x1b[5 q")
	if got := filter.Write(sequence); !bytes.Equal(got, sequence) {
		t.Fatalf("unlocked Write = %q, want it kept", got)
	}

	filter.SetLocked(true)
	if !filter.Locked() {
		t.Fatal("Locked = false after SetLocked(true)")
	}
	if got := filter.Write(sequence); len(got) != 0 {
		t.Errorf("locked Write = %q, want it dropped", got)
	}
}

func TestPendingSequenceIsDroppedUnderNewLock(t *testing.T) {
	filter := New(false)

	// The sequence starts while unlocked and finishes after locking.
	if got := filter.Write([]byte("\x1b[5 ")); len(got) != 0 {
		t.Fatalf("first chunk = %q, want it buffered", got)
	}

	filter.SetLocked(true)
	if got := filter.Write([]byte("q")); len(got) != 0 {
		t.Errorf("second chunk = %q, want dropped", got)
	}
}

func TestOverlongSequenceIsFlushed(t *testing.T) {
	filter := New(true)

	long := append([]byte("\x1b["), bytes.Repeat([]byte("1;"), maxSequence)...)
	got := filter.Write(long)
	if len(got) == 0 {
		t.Error("overlong sequence was swallowed instead of flushed")
	}
}
