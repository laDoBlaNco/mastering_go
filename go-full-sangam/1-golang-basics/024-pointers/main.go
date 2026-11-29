package main

import "fmt"

func main() {
	// stores the memory address of a value
	// &x -> address of x (makes the pointer)
	// *p -> dereferences the address. Meaning you can read/write based on
	// 		the address
	score := 10
	fmt.Println("before:", score)
	addScore(&score) // NOTE: we aren't returning anything
	fmt.Println("after:", score)
}

// keep in mind that *int is the pointer type, but as mentioned I can also think
// about as saying the argument must be something I can dereference.
// Either way its better for me to have the following mental model:
// *T -> pointer type
// &arg -> argument is actually the address of a value
// *arg -> dereferencing the arg in the func body to work with the actual
// 		value rather than a copy of the value. its still all pass by copy
//		but here its a copy of an address or pointer
func addScore(score *int) {
	*score+=5
}
