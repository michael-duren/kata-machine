// Package validparens is the matching brackets stack kata.
package validparens

// IsValid reports whether every bracket in s, drawn from ()[]{}, is closed by the same type in the right order.
// Template: push openers; on a closer, the stack top must be its partner; the stack must end empty.
func IsValid(s string) bool {
	pair := map[byte]byte{')': '(', ']': '[', '}': '{'}
	var stack []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		open, closer := pair[c]
		if !closer {
			stack = append(stack, c)
			continue
		}
		if len(stack) == 0 || stack[len(stack)-1] != open {
			return false
		}
		stack = stack[:len(stack)-1]
	}
	return len(stack) == 0
}

// EvalRPN evaluates a reverse Polish notation expression of integers and + - * / (truncating division).
func EvalRPN(tokens []string) int {
	var stack []int
	for _, tok := range tokens {
		switch tok {
		case "+", "-", "*", "/":
			b, a := stack[len(stack)-1], stack[len(stack)-2]
			stack = stack[:len(stack)-2]
			switch tok {
			case "+":
				stack = append(stack, a+b)
			case "-":
				stack = append(stack, a-b)
			case "*":
				stack = append(stack, a*b)
			default:
				stack = append(stack, a/b)
			}
		default:
			n := 0
			neg := tok[0] == '-'
			for _, ch := range tok {
				if ch >= '0' && ch <= '9' {
					n = n*10 + int(ch-'0')
				}
			}
			if neg {
				n = -n
			}
			stack = append(stack, n)
		}
	}
	return stack[0]
}
