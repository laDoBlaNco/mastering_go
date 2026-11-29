package main

import "fmt"

// ...T is the counterpart to spread operator. Note this is on the T while
// spread is on the actual collection variable
func sumAll(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	fmt.Println(sumAll(1, 2, 3, 4, 5, 6, 7, 8, 9, 10))

	values := []int{10, 20, 30, 40, 50}
	fmt.Println(sumAll(values...))

	// anony functions, only func that can be declared inside another
	// here we assign an anony to a variable
	res := func(n int) int {
		return n * 2
	}
	fmt.Println(res(2))
	fmt.Println()

	// IFFE in Go
	res1 := func(a, b int) int {
		return a + b
	}(5, 10)
	fmt.Println(res1)

}
