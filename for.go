package main

import "fmt"

func ForLoop() {
	n := 10
	for i := 0; i < n; i++ {
		if i == 2 {
			continue
		} else if i == 3 {
			fmt.Println("Threee")
		} else {
			fmt.Println(i)
		}
	}
}
