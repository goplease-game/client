package config

import "testing"

func TestStartWindowSize(t *testing.T) {
	cases := []struct {
		name         string
		window       *Window
		wantW, wantH int
	}{
		{"never resized", nil, 1000, 750},
		{"resized", &Window{Width: 1280, Height: 900}, 1280, 900},
		{"broken", &Window{Width: 0, Height: 900}, 1000, 750},
		{"too small", &Window{Width: 150, Height: 100}, 1000, 750},
	}
	for _, c := range cases {
		conf := &Config{WindowW: 1000, WindowH: 750, Window: c.window}
		if w, h := conf.StartWindowSize(); w != c.wantW || h != c.wantH {
			t.Errorf("%s: got %dx%d, want %dx%d", c.name, w, h, c.wantW, c.wantH)
		}
	}
}
