package arena

import "testing"

func TestHeartSplitY(t *testing.T) {
	const size = 34 // the source size: the heart spans rows 2 to 30
	cases := []struct {
		name      string
		hp, maxHP int
		want      int
	}{
		{"full", 50, 50, 0},
		{"over max", 60, 50, 0},
		{"no max", 5, 0, 0},
		{"half", 25, 50, 17}, // 2 + 0.5*29 = 16.5, rounds to 17
		{"one point lost shows the least gap", 49, 50, 5}, // 2 + 0.1*29 = 4.9
		{"dead is all grey", 0, 50, 31},
		{"below zero is all grey", -3, 50, 31},
	}
	for _, c := range cases {
		if got := heartSplitY(c.hp, c.maxHP, size); got != c.want {
			t.Errorf("%s: heartSplitY(%d, %d) = %d, want %d", c.name, c.hp, c.maxHP, got, c.want)
		}
	}
}
