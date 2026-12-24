package differenceofsquares

func SquareOfSum(n int) int {
	//panic("Please implement the SquareOfSum function")
	if n <= 0{
		return 0
	}  
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i;
	}
	return sum * sum
}

func SumOfSquares(n int) int {
	//panic("Please implement the SumOfSquares function")
	if n <= 0{
		return 0
	}  
	result := 0
	for i := 1; i <= n; i++ {
		result += i * i
	}

	return result;
}

func Difference(n int) int {
	// panic("Please implement the Difference function")
	return SquareOfSum(n) - SumOfSquares(n)
}
