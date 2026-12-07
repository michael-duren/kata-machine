package validparens

import "testing"

func TestIsValid(t *testing.T) {
	cases := map[string]bool{
		"()": true, "()[]{}": true, "{[]}": true, "": true, "([{}])": true,
		"(]": false, "([)]": false, "(": false, ")": false, "(()": false, "]": false,
	}
	for s, want := range cases {
		if got := IsValid(s); got != want {
			t.Errorf("IsValid(%q) = %v; want %v", s, got, want)
		}
	}
}

func TestEvalRPN(t *testing.T) {
	cases := []struct {
		tokens []string
		want   int
	}{
		{[]string{"2", "1", "+", "3", "*"}, 9},
		{[]string{"4", "13", "5", "/", "+"}, 6},
		{[]string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"}, 22},
		{[]string{"7"}, 7},
		{[]string{"3", "-4", "-"}, 7},
	}
	for _, c := range cases {
		if got := EvalRPN(c.tokens); got != c.want {
			t.Errorf("EvalRPN(%v) = %d; want %d", c.tokens, got, c.want)
		}
	}
}
