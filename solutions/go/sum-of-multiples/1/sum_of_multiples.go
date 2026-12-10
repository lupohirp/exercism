package sumofmultiples

import "slices"

func SumMultiples(limit int, divisors ...int) int {

	multiplies := make([]int, 0)
	sumOfMultiplies := 0

	for i := range divisors {
		if divisors[i]%limit == 0 {
			continue
		}
		for j := divisors[i]; j < limit; j += divisors[i] {
			if !slices.Contains(multiplies, j) {
				multiplies = append(multiplies, j)
			}
		}
	}

	for _, v := range multiplies {
		sumOfMultiplies += v
	}

	return sumOfMultiplies
}
