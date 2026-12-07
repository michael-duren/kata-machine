// Package numbertheory is the GCD, sieve and fast exponentiation kata.
package numbertheory

// GCD returns the greatest common divisor of non-negative a and b. Template: for b != 0 { a, b = b, a % b }.
func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM returns the least common multiple of positive a and b, dividing before multiplying to avoid overflow.
func LCM(a, b int) int {
	return a / GCD(a, b) * b
}

// Primes returns every prime <= n using the sieve of Eratosthenes, crossing out from p*p in steps of p.
func Primes(n int) []int {
	if n < 2 {
		return []int{}
	}
	composite := make([]bool, n+1)
	var out []int
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		out = append(out, p)
		for m := p * p; m <= n; m += p {
			composite[m] = true
		}
	}
	return out
}

// ModPow returns base^exp mod m (exp >= 0, m >= 1) by binary exponentiation: square base, multiply on set bits.
func ModPow(base, exp, m int) int {
	result := 1 % m
	base %= m
	if base < 0 {
		base += m
	}
	for exp > 0 {
		if exp&1 == 1 {
			result = result * base % m
		}
		base = base * base % m
		exp >>= 1
	}
	return result
}
