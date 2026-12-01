package app

import (
	"os"
	"testing"

	"termiz/internal/config"
)

func TestLocalDirectory(t *testing.T) {
	hostname, err := os.Hostname()
	if err != nil {
		t.Fatalf("hostname: %v", err)
	}

	cases := []struct {
		in   string
		want string
	}{
		{"file://localhost/Users/example/Code", "/Users/example/Code"},
		{"file://" + hostname + "/tmp", "/tmp"},
		{"file:///tmp", "/tmp"},
		{"file://otherhost/etc", ""},
		{"http://localhost/tmp", ""},
		{"relative/path", ""},
		{"not a url", ""},
		{"", ""},
	}

	for _, c := range cases {
		if got := localDirectory(c.in); got != c.want {
			t.Errorf("localDirectory(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestColorFGBG(t *testing.T) {
	if got := colorFGBG(config.Default()); got != "15;0" {
		t.Errorf("default COLORFGBG = %q, want 15;0", got)
	}

	light := config.Default()
	light.Theme.Name = "3024 Day"
	if got := colorFGBG(light); got != "0;15" {
		t.Errorf("light COLORFGBG = %q, want 0;15", got)
	}

	dark := config.Default()
	dark.Theme.Name = "3024 Night"
	if got := colorFGBG(dark); got != "15;0" {
		t.Errorf("dark COLORFGBG = %q, want 15;0", got)
	}
}
