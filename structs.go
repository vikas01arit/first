package main

import "fmt"

type person struct {
	name string
	age  int
}

func Struct() {
	p := person{"vikas", 20}
	p.age = 25
	fmt.Println(p.name)
	fmt.Println(p.age)
}
