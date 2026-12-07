package wordladder

import "testing"

func TestLadderLength(t *testing.T) {
	words := []string{"hot", "dot", "dog", "lot", "log", "cog"}
	if got := LadderLength("hit", "cog", words); got != 5 {
		t.Errorf("LadderLength = %d; want 5", got)
	}
	if got := LadderLength("hit", "cog", words[:5]); got != 0 {
		t.Errorf("LadderLength without end = %d; want 0", got)
	}
	if got := LadderLength("a", "c", []string{"a", "b", "c"}); got != 2 {
		t.Errorf("LadderLength(a, c) = %d; want 2", got)
	}
	if got := LadderLength("abc", "xyz", []string{"xyz"}); got != 0 {
		t.Errorf("LadderLength unreachable = %d; want 0", got)
	}
}

func TestOpenLock(t *testing.T) {
	cases := []struct {
		dead   []string
		target string
		want   int
	}{
		{[]string{"0201", "0101", "0102", "1212", "2002"}, "0202", 6},
		{[]string{"8888"}, "0009", 1},
		{[]string{"8887", "8889", "8878", "8898", "8788", "8988", "7888", "9888"}, "8888", -1},
		{[]string{"0000"}, "8888", -1},
		{nil, "0000", 0},
	}
	for _, c := range cases {
		if got := OpenLock(c.dead, c.target); got != c.want {
			t.Errorf("OpenLock(%v, %s) = %d; want %d", c.dead, c.target, got, c.want)
		}
	}
}
