package shellpath

import "testing"

func TestParseUserShell(t *testing.T) {
	cases := []struct {
		out  string
		want string
	}{
		{"UserShell: /bin/zsh\n", "/bin/zsh"},
		{"UserShell: /opt/homebrew/bin/fish", "/opt/homebrew/bin/fish"},
		{"", ""},
		{"garbage", ""},
	}

	for _, c := range cases {
		if got := parseUserShell(c.out); got != c.want {
			t.Errorf("parseUserShell(%q) = %q, want %q", c.out, got, c.want)
		}
	}
}

func TestLoginFallsBackToTheEnvironment(t *testing.T) {
	t.Setenv("SHELL", "/bin/zsh")
	if got := Login(); got != "/bin/zsh" {
		t.Errorf("Login = %q, want $SHELL", got)
	}
}
