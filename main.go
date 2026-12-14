package main

import "fmt"

func main(){
	// =============== fmt.Print() ==============
	fmt.Print("hello")
	fmt.Print("world")
	// output helloworld%

	fmt.Print("\n\n") // just a new line for clarity 

	fmt.Print("hello \n")
	fmt.Print("world \n")
	/*
	output: 
	hello 
	world 
	*/

	fmt.Print(1, 2, 3) // 1, 2, 3%
	fmt.Print("\n \n")
	
	fmt.Print(1, "two", 3) // 1two3%

	fmt.Print("\n")    
	
	fmt.Print(1, "\n", 2, "\n", 3, "\n")
	/*
	Output: 
		1
		2
		3%  
	*/

	// ================== fmt.Println() ================
	// The Println() function is similar to Print() with the difference that a whitespace is added between the arguments, and a newline is added at the end:
	fmt.Println("hello")
	fmt.Println("world")
	// output: 
	// hello 
	// world 
	

	


}