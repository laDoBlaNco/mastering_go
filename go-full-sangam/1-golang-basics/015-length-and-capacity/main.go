package main

import "fmt"

func main() {
	fmt.Println()

	// len => how many elements we actually have
	// cap => how many elements we can actually store
	scores := make([]int, 0, 5) // creating a slice with a given length and capacity
	fmt.Println("after appending 100", scores, len(scores), cap(scores))

	scores = append(scores, 100)
	scores = append(scores, 200, 3000)
	fmt.Println("after append 200, 3000", scores, len(scores), cap(scores))

	scores = append(scores, 45, 55)
	fmt.Println("after append 45, 55", scores, len(scores), cap(scores))

	// when we exceed capacity, Go grows the backing array (usually doubling it)
	scores = append(scores, 60)
	fmt.Println("after append 60", scores, len(scores), cap(scores))

	todos := []string{"do youtube", "workout"}
	more := []string{"learn Go"}

	// ... spread operator in Go
	todos = append(todos, more...)
	fmt.Println(todos)

}
