package main

import "fmt"

const city = "Jaipur"

func main() {
	var name string = "Bhagyansh"
	age := 24
	height := 1.75

	fmt.Printf("My name is %s, I am %d years old, %.2f m tall, and I live in %s.\n", name, age, height, city)
	fmt.Printf("Types: name=%T age=%T height=%T city=%T\n", name, age, height, city)
}
