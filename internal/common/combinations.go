package common

func CombinationWithRepetition(n, r int) [][]int {

	if r == 0 {
		return [][]int{{}}
	}

	if n == 0 {
		return nil
	}

	comb := [][]int{}

	for _, c := range CombinationWithRepetition(n, r-1) {
		for i := 0; i < n; i++ {
			comb = append(comb, append(c, i))
		}
	}

	return comb

}
