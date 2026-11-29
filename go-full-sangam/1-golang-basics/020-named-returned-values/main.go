package main

import "fmt"

func divide(a, b int) (john, kevin int) {
	john = a / b
	kevin = a + b
	return // naked return will return current values of named returns
	// better not to use naked returns, unless in very simple functions
	// may hurt readability. 
}

func main() {

	q, r := divide(10, 10)
	fmt.Println(q, r)

}
