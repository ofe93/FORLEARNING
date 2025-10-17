package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}

	var result []int
	for i := min; i < max; i++ {
		var result[i] = min + 1
	}
	return result
}