// Package wordladder is the BFS over an implicit state graph kata.
package wordladder

// LadderLength returns the number of words in the shortest transformation from begin to end, changing one letter
// per step with every intermediate word in words, or 0 if impossible. Template: BFS where neighbors are generated.
func LadderLength(begin, end string, words []string) int {
	dict := map[string]bool{}
	for _, w := range words {
		dict[w] = true
	}
	if !dict[end] {
		return 0
	}
	queue := []string{begin}
	seen := map[string]bool{begin: true}
	for steps := 1; len(queue) > 0; steps++ {
		for range len(queue) {
			w := queue[0]
			queue = queue[1:]
			if w == end {
				return steps
			}
			b := []byte(w)
			for i := range b {
				orig := b[i]
				for c := byte('a'); c <= 'z'; c++ {
					b[i] = c
					next := string(b)
					if dict[next] && !seen[next] {
						seen[next] = true
						queue = append(queue, next)
					}
				}
				b[i] = orig
			}
		}
	}
	return 0
}

// OpenLock returns the fewest wheel turns from "0000" to target on a 4-wheel lock avoiding deadends, or -1.
func OpenLock(deadends []string, target string) int {
	seen := map[string]bool{}
	for _, d := range deadends {
		seen[d] = true
	}
	if seen["0000"] {
		return -1
	}
	seen["0000"] = true
	queue := []string{"0000"}
	for steps := 0; len(queue) > 0; steps++ {
		for range len(queue) {
			cur := queue[0]
			queue = queue[1:]
			if cur == target {
				return steps
			}
			b := []byte(cur)
			for i := range b {
				orig := b[i]
				for _, delta := range []byte{1, 9} {
					b[i] = '0' + (orig-'0'+delta)%10
					next := string(b)
					if !seen[next] {
						seen[next] = true
						queue = append(queue, next)
					}
				}
				b[i] = orig
			}
		}
	}
	return -1
}
