package main

import (
	"fmt"
	"log"
	"strconv"
)

func main() {
	// Go doesn't use Exceptions for normal failures. errors are just
	// values in Go
	// functions -> returns errors as normal return values

	// val,err := something()
	// if err != nil {handle the err}
	// forces us to deal with and think about handling all errors not just
	// catching everything

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	input := "3"
	level, err := parseLevel(input)
	if err != nil {
		return err
	}
	fmt.Println("selected level", level)
	return nil

}

func parseLevel(s string) (int, error) {
	// error return pattern (value,err)
	// nil error -> success
	// non nil  -> failure

	// pattern
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("level must be a number")
	}
	if n < 1 || n > 5 {
		return 0, fmt.Errorf("level must be between 1 and 5")
	}

	return n, nil

}
