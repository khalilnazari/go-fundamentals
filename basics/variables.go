package utils

import "fmt"

func goVariables() {
	// single line comment 
	/**
		 multi 
		 line 
		 comment 
		 in Go programming language. 
	*/


	// print output
	fmt.Println("hello world")

	// Variable naming 
	// camelCaseVariable = ""
	// PascalCaseVariable = ""
	// snake_case_variable = ""
	// variable_with_12 = ""

	// declare + init ariable using specific type 
	var myname string= "khalil"
	var myage int = 12
	var mymoney float32 = 1200.12
	var amactive bool = true
	mymoney = 12000000

	// constant variable 
	const COUNT = 12
	// COUNT = 1200 // const error 

	fmt.Println(myname, myage, mymoney, amactive)


	// declare + init variable using := ,infer type
	myName := "kahlil"
	myAge := 12
	myMoney := 1200.23
	amActive := false 

	// myName = 12 // type error since it was string type

	fmt.Println(myMoney, myAge, myName, amActive)


	// delcare without initial value 
	var a string 
	var b int 
	var c bool 
	fmt.Println(a, b, c) // output: "" 0 false 
	a = "this is A"
	b = 12000
	c = true 
	fmt.Println(a, b, c) // output: "" 0 false 

	// declare variable without value using := 
	// a :=  // it's impossible to do it. 


	// multi variable declaration 
	var one, tow, three, four int = 1, 2, 3, 4
	fmt.Println(one, tow, three, four)

	var sone, stow, sthree, sfour string = "one", "tow", "three", "four"
	fmt.Println(sone, stow, sthree, sfour)

	var mystr, mynum = 9, "hello"
	fmt.Println(mystr, mynum)
	
	myStr, myNum := "hello", 100
	fmt.Println(myStr, myNum)


	// Declaring variable in block 
	var (
     my_age int
     my_int int = 1
     my_word string = "hello"
   )

  fmt.Println(my_age, my_int, my_word)
}