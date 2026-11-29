package greet

import "strings"

// since this isn't package main, its a usable library pkg we can import

// exported functions start with capital letters
// other packages can call it, similar to doing export or module.exports
// in node
func Hello(name string) string {
	clean := normalizeName(name)
	return "Hello, " + clean
}

// NOTE this is lowercase meaning its not exported
func normalizeName(name string) string {
	n := strings.TrimSpace(name)
	if n == "" {
		return "Guest"
	}
	return strings.ToUpper(n)
}
