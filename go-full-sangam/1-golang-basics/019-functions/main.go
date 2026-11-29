package main

import "fmt"

// named functions - named functions must be declared at package level
func add(a, b int) int {
	return a + b
}

// multiple returns
func sumAndProduct(a int,b int)(int,int){
	return a+b,a*b
}

func main() {
	sum1 := add(10, 20)
	fmt.Println(sum1)

	s,p:=sumAndProduct(6,5)
	fmt.Println(s,p)
	onlysum,_:=sumAndProduct(10,2)
	fmt.Println(onlysum)
	fmt.Println()
	
	
}
