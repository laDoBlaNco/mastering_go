package main

import "fmt"

func main(){
	isLogged := true // inferred as bool type
	isAdmin := false
	hasSubscription := true

	// AND &&
	canOpenDashboard := isLogged && hasSubscription

	canDeletePost := isAdmin || (isLogged && hasSubscription)

	fmt.Println(canOpenDashboard,canDeletePost)

	age := 25
	isAdult := age > 18
	fmt.Println(isAdult)

}