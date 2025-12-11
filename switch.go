package main

import "fmt"

func Switch() {
	i := 78
	switch i {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("Two")
	case 3:
		fmt.Print("Three")
	default:
		fmt.Println("Greater than Three")
	}
}
