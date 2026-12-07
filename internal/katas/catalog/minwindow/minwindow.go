// Package minwindow is the minimum covering window kata.
package minwindow

// MinWindow returns the shortest substring of s containing every byte of t with multiplicity, leftmost on ties, or "".
// Template: need counts plus a missing counter; expand r until missing == 0, then shrink l while still valid.
func MinWindow(s, t string) string {
	if t == "" {
		return ""
	}
	var need [256]int
	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}
	missing := len(t)
	bestL, bestLen := 0, -1
	l := 0
	for r := 0; r < len(s); r++ {
		if need[s[r]] > 0 {
			missing--
		}
		need[s[r]]--
		for missing == 0 {
			if bestLen < 0 || r-l+1 < bestLen {
				bestL, bestLen = l, r-l+1
			}
			need[s[l]]++
			if need[s[l]] > 0 {
				missing++
			}
			l++
		}
	}
	if bestLen < 0 {
		return ""
	}
	return s[bestL : bestL+bestLen]
}
