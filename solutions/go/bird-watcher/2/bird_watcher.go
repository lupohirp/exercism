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

	currentWeek := 1
	sum := 0

	for k, v := range birdsPerDay {
		if k > 0 && k%7 == 0 {
			currentWeek += 1
		}

		if week == currentWeek {
			sum += v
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
