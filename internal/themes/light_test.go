package themes

import "testing"

func TestIsLight(t *testing.T) {
	cases := []struct {
		theme Theme
		want  bool
	}{
		{Theme{Name: "Default"}, false},
		{Theme{Background: "#f7f7f7"}, true},
		{Theme{Background: "#fdf6e3"}, true},
		{Theme{Background: "#002b36"}, false},
		{Theme{Background: "#1a1a1a"}, false},
		{Theme{Background: "not a color"}, false},
	}

	for _, c := range cases {
		if got := c.theme.IsLight(); got != c.want {
			t.Errorf("%s (background %q) IsLight = %t, want %t", c.theme.Name, c.theme.Background, got, c.want)
		}
	}
}

func TestCorpusHasBothLightAndDarkThemes(t *testing.T) {
	var light, dark int
	for _, theme := range All() {
		if theme.IsLight() {
			light++
		} else {
			dark++
		}
	}
	if light == 0 || dark == 0 {
		t.Errorf("light = %d, dark = %d; want both in the corpus", light, dark)
	}
}

func TestBackgroundRGB(t *testing.T) {
	r, g, b, ok := (Theme{Background: "#0D2847"}).BackgroundRGB()
	if !ok {
		t.Fatal("BackgroundRGB = false, want true")
	}
	if r != 0x0d || g != 0x28 || b != 0x47 {
		t.Errorf("rgb = %d, %d, %d; want 13, 40, 71", r, g, b)
	}

	if _, _, _, ok := (Theme{Name: "Default"}).BackgroundRGB(); ok {
		t.Error("BackgroundRGB on Default = true, want false")
	}
}
