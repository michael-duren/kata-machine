package wordsearch

import "testing"

func TestExist(t *testing.T) {
	board := func() [][]byte {
		return [][]byte{[]byte("ABCE"), []byte("SFCS"), []byte("ADEE")}
	}
	cases := map[string]bool{
		"ABCCED": true, "SEE": true, "ABCB": false, "ASADFBCCEESE": true, "Z": false, "ECCB": true, "AA": false,
	}
	for word, want := range cases {
		b := board()
		if got := Exist(b, word); got != want {
			t.Errorf("Exist(%q) = %v; want %v", word, got, want)
		}
		if string(b[0])+string(b[1])+string(b[2]) != "ABCESFCSADEE" {
			t.Errorf("Exist(%q) did not restore the board", word)
		}
	}
}
