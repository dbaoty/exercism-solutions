// Package weather does stuff.
package weather

// CurrentCondition is a string variable.
var CurrentCondition string

// CurrentLocation is a string variable.
var CurrentLocation string

// Forecast is a function.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
