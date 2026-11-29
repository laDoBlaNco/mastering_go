package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {

	u := User{Name: "Ladoblanco", Age: 49}
	fmt.Println(u)
	u.Birthday()
	fmt.Println(u)
	

}

// Now the pointer receiver is again assoicating a function to a specific
// type, but this time, it allows us to change values on that original instance
// of said type. Rather than receiving a value (copy) of our user, we will pass
// the memory address of the actual user. Like using 'this' to actually mutate
// the original object in JS. Remember *User means its expecting an address 
func(u *User) Birthday(){
	u.Age++
}
