package darts
import "math"

func Score(x, y float64) int {
	// panic("Please implement the Score function")
	dis := math.Sqrt(x * x + y * y)
	if dis <= 1 {
		return 10
	}else if dis <= 5 {
		return 5 
	}else if dis <= 10 {
		return 1
	}else {
		return 0
	}
}
