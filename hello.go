package main

import "fmt"

func main() {
	var name string

	fmt.Print("Enter your name...")
	
	_, err :=fmt.Scan(&name)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Your name is:",name)
	
}