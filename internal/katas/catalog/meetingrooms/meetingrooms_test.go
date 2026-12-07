package meetingrooms

import "testing"

func TestMinRooms(t *testing.T) {
	cases := []struct {
		in   [][2]int
		want int
	}{
		{[][2]int{{0, 30}, {5, 10}, {15, 20}}, 2},
		{[][2]int{{7, 10}, {2, 4}}, 1},
		{[][2]int{{1, 5}, {5, 10}}, 1},
		{[][2]int{{1, 10}, {2, 9}, {3, 8}, {4, 7}}, 4},
		{nil, 0},
	}
	for _, c := range cases {
		if got := MinRooms(c.in); got != c.want {
			t.Errorf("MinRooms(%v) = %d; want %d", c.in, got, c.want)
		}
	}
}

func TestCanAttendAll(t *testing.T) {
	if CanAttendAll([][2]int{{0, 30}, {5, 10}, {15, 20}}) {
		t.Error("overlapping meetings reported attendable")
	}
	if !CanAttendAll([][2]int{{7, 10}, {2, 4}, {4, 7}}) {
		t.Error("back-to-back meetings reported overlapping")
	}
}

func TestMaxOverlap(t *testing.T) {
	cases := []struct {
		in   [][2]int
		want int
	}{
		{[][2]int{{1, 5}, {5, 10}}, 2},
		{[][2]int{{1, 2}, {3, 4}}, 1},
		{[][2]int{{1, 10}, {2, 3}, {2, 5}, {4, 8}}, 3},
	}
	for _, c := range cases {
		if got := MaxOverlap(c.in); got != c.want {
			t.Errorf("MaxOverlap(%v) = %d; want %d", c.in, got, c.want)
		}
	}
}
