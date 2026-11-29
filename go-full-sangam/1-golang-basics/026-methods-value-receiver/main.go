package main

import "fmt"

type User struct {
	Name string
	Age  int
}

// methods are just functions ASSOCIATED  with specific types
// here we are creating a method associated to our User type
// Now the Value reciever just means that we are passing our type
// to the method (similar to 'this' or 'self' in other langs) as a value
// or copy, meaning to get a change we'll need to RETURN a result, similar
// to our 'toSorted()' or 'toReversed()' methods in JS arrays.

// I like to think about it just as we are working with objects in JS
// Array.prototype.method = function(){...} Then all of our arrays
// have that method associated. Whether we mutate or not depends on whether
// we use 'this' or not. for Go, it'll depend on whether we use
// Value Receiver or Pointer Receiver

func main() {

	u := User{Name: "Kevin", Age: 49}
	fmt.Println(u.intro())
	
}

// Value receiver means this method receives a COPY of the User
func (u User) intro() string {
	return fmt.Sprintf("Hi, I am %s", u.Name)
}
