package arrays

func Sum(array []int) int {
	add := func(acc, x int) int { return acc + x }
	return Reduce(array, add, 0)
}

func SumAllTails(numberToSum ...[]int) []int {
	sumTail := func(acc, x []int) []int {
		if len(x) == 0 {
			return append(acc, 0)
		} else {
			tail := x[1:]
			return append(acc, Sum(tail))
		}
	}

	return Reduce(numberToSum, sumTail, []int{})
}

func Reduce[T any](collection []T, f func(T, T) T, initialValue T) T {
	var resultValue = initialValue
	for _, value := range collection {
		resultValue = f(resultValue, value)
	}
	return resultValue
}
