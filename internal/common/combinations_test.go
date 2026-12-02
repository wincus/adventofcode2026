package common

import "testing"

func TestCombinationWithRepetition(t *testing.T) {

	type test struct {
		n, r int
		want [][]int
	}

	tests := []test{
		{
			n:    0,
			r:    0,
			want: [][]int{{}},
		},
		{
			n:    0,
			r:    1,
			want: nil,
		},
		{
			n:    1,
			r:    0,
			want: [][]int{{}},
		},
		{
			n:    1,
			r:    1,
			want: [][]int{{0}},
		},
		{
			n:    2,
			r:    1,
			want: [][]int{{0}, {1}},
		},
		{
			n:    2,
			r:    2,
			want: [][]int{{0, 0}, {0, 1}, {1, 0}, {1, 1}},
		},
		{
			n:    3,
			r:    2,
			want: [][]int{{0, 0}, {0, 1}, {0, 2}, {1, 0}, {1, 1}, {1, 2}, {2, 0}, {2, 1}, {2, 2}},
		},
		{
			n:    3,
			r:    3,
			want: [][]int{{0, 0, 0}, {0, 0, 1}, {0, 0, 2}, {0, 1, 0}, {0, 1, 1}, {0, 1, 2}, {0, 2, 0}, {0, 2, 1}, {0, 2, 2}, {1, 0, 0}, {1, 0, 1}, {1, 0, 2}, {1, 1, 0}, {1, 1, 1}, {1, 1, 2}, {1, 2, 0}, {1, 2, 1}, {1, 2, 2}, {2, 0, 0}, {2, 0, 1}, {2, 0, 2}, {2, 1, 0}, {2, 1, 1}, {2, 1, 2}, {2, 2, 0}, {2, 2, 1}, {2, 2, 2}},
		},
	}

	for _, test := range tests {
		got := CombinationWithRepetition(test.n, test.r)

		if len(got) != len(test.want) {
			t.Errorf("got %v, want %v", got, test.want)
		}

		for i := range got {
			for j := range got[i] {
				if got[i][j] != test.want[i][j] {
					t.Errorf("got %v, want %v", got, test.want)
				}
			}
		}
	}

}
