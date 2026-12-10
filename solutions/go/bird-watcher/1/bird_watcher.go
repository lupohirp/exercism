package birdwatcher

// TotalBirdCount return the total bird count by summing
// the individual day's counts.
func TotalBirdCount(birdsPerDay []int) int {

	sum := 0
	for _, v := range birdsPerDay {
		sum += v
	}

	return sum
}

// BirdsInWeek returns the total bird count by summing
// only the items belonging to the given week.
func BirdsInWeek(birdsPerDay []int, week int) int {

	whichWeek := 1
	sum := 0
	for i := 0; i <= len(birdsPerDay); i++ {
		if i > 0 && i%7 == 0 {
			whichWeek += 1
		}

		if week == whichWeek {
			sum += birdsPerDay[i]
		}
	}

	return sum
}

// FixBirdCountLog returns the bird counts after correcting
// the bird counts for alternate days.
func FixBirdCountLog(birdsPerDay []int) []int {

	for k, v := range birdsPerDay {
		if k%2 == 0 {
			birdsPerDay[k] = v + 1
		}
	}

	return birdsPerDay

}
