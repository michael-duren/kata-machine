package wordbreak

import "testing"

func TestWordBreak(t *testing.T) {
	cases := []struct {
		s    string
		dict []string
		want bool
	}{
		{"leetcode", []string{"leet", "code"}, true},
		{"applepenapple", []string{"apple", "pen"}, true},
		{"catsandog", []string{"cats", "dog", "sand", "and", "cat"}, false},
		{"", []string{"a"}, true},
		{"aaaaaaab", []string{"a", "aa", "aaa"}, false},
	}
	for _, c := range cases {
		if got := WordBreak(c.s, c.dict); got != c.want {
			t.Errorf("WordBreak(%q) = %v; want %v", c.s, got, c.want)
		}
	}
}

func TestNumDecodings(t *testing.T) {
	cases := map[string]int{"12": 2, "226": 3, "06": 0, "10": 1, "27": 1, "11106": 2, "1": 1}
	for s, want := range cases {
		if got := NumDecodings(s); got != want {
			t.Errorf("NumDecodings(%q) = %d; want %d", s, got, want)
		}
	}
}
