// Package weather provides forecast.
package weather

var (
	// CurrentCondition represent the current condition of the location.
	CurrentCondition string
	// CurrentLocation represent the Location of the weather we are asking for.
	CurrentLocation string
)

// Forecast:  This method outputs the forecast.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
