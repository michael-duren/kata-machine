package numbertheory

import (
	"slices"
	"testing"
)

func TestGCDLCM(t *testing.T) {
	cases := []struct{ a, b, gcd, lcm int }{{12, 18, 6, 36}, {7, 13, 1, 91}, {100, 10, 10, 100}, {1, 1, 1, 1}}
	for _, c := range cases {
		if got := GCD(c.a, c.b); got != c.gcd {
			t.Errorf("GCD(%d, %d) = %d; want %d", c.a, c.b, got, c.gcd)
		}
		if got := LCM(c.a, c.b); got != c.lcm {
			t.Errorf("LCM(%d, %d) = %d; want %d", c.a, c.b, got, c.lcm)
		}
	}
	if GCD(0, 5) != 5 || GCD(5, 0) != 5 {
		t.Error("GCD with zero")
	}
}

func TestPrimes(t *testing.T) {
	if got, want := Primes(30), []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29}; !slices.Equal(got, want) {
		t.Errorf("Primes(30) = %v; want %v", got, want)
	}
	if got := Primes(1); len(got) != 0 {
		t.Errorf("Primes(1) = %v", got)
	}
	if got := len(Primes(100000)); got != 9592 {
		t.Errorf("len(Primes(100000)) = %d; want 9592", got)
	}
}

func TestModPow(t *testing.T) {
	cases := []struct{ b, e, m, want int }{{2, 10, 1000, 24}, {3, 0, 7, 1}, {5, 3, 1, 0}, {2, 62, 1000000007, 145586002}, {-2, 3, 5, 2}}
	for _, c := range cases {
		if got := ModPow(c.b, c.e, c.m); got != c.want {
			t.Errorf("ModPow(%d, %d, %d) = %d; want %d", c.b, c.e, c.m, got, c.want)
		}
	}
}
