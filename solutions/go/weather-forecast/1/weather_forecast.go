// Package weather 这是一个天气预测的包.
package weather

var (
	// CurrentCondition 当前情况.
	CurrentCondition string 
	// CurrentLocation 当前位置.
	CurrentLocation  string
)

// Forecast 这是一个预测天气的函数.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
