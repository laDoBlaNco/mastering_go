package main

import "fmt"

// struct groups related fields into one type T
type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func main() {
	u1 := User{
		ID:    1,
		Name:  "Ladoblanco",
		Email: "email@email.com",
		Age:   49,
	}
	fmt.Println(u1, u1.ID, u1.Email)
	fmt.Println()

	u1.Age = 55 // mutable by default

	fmt.Println(u1)
	fmt.Println()

	// partial initialization => zero default values
	u2 := User{
		Name: "Odalis",
		Email: "another@email.com",
	}
	fmt.Println(u2)

}
