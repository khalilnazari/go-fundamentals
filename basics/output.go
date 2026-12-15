package utils

import "fmt"

func goOutputs() {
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
	

	// =================== fmt.Printf() ==================
  // %v prints value 
	// %T prints Type 

	var i string = "hello"
	var j int = 2100

	fmt.Printf("i has value: %v and type: %T \n", i, i)
	fmt.Printf("j has value: %v and type: %T \n", j, j)

}

func outputFormattingVerb() {
	// ============== General Formatting Verbs ==============
	var int = 12
	var txt = "Hello go!!"
	
	// %v
	fmt.Printf("General verb: %v\n", int) // 12.6
	fmt.Printf("General verb: %v\n", txt) // Hello go!!
	fmt.Printf("General verb: %v%%\n", int) // 12.6%
	
	// %#v 
	fmt.Printf("General verb: %#v\n", int) // 12.6
	fmt.Printf("General verb: %#v\n", txt) // "Hello go!!"

	// %T 
	fmt.Printf("General verb: %T\n", int) // float64
	fmt.Printf("General verb: %T\n", txt) // string

	// %% 
	fmt.Printf("General verb: %v%% \n", int) // 12.6% 


	// =============== Integer Formatting Verbs ===============
	var intNum = 12
	// base 2
	fmt.Printf("Integer verb:  %b\n", intNum) // 1100

	// based 10
  fmt.Printf("Integer verb:  %d\n", intNum) // 12

	// base 10 and always show sign 
  fmt.Printf("Integer verb:  %+d\n", intNum) // +12 

	// base 8
  fmt.Printf("Integer verb:  %o\n", intNum) // 14 

	// base 8 with leading Oo
  fmt.Printf("Integer verb:  %O\n", intNum) // Oo14 

	// base 16, lowercase 
  fmt.Printf("Integer verb:  %x\n", intNum) // c

	// base 16, uppercase 
  fmt.Printf("Integer verb:  %X\n", intNum) // C 

	// base 16, with leading 0x
  fmt.Printf("Integer verb:  %#x\n", intNum) // 0xc

	// pad with spaces (width 4, right justified)
  fmt.Printf("Integer verb:  %4d\n", intNum) //   12 (4 spaces before 12)
  fmt.Printf("Integer verb:  %12d\n", intNum) //         12 (12 spaced before 12)

	// pad with spaces (width 4, left justified)
	fmt.Printf("Integer verb:  %-4d\n", intNum)  // 12 
	fmt.Printf("Integer verb:  %-10d\n", intNum) // 12 

	// pad with zeroes (width 4)
  fmt.Printf("Integer verb:  %04d\n", intNum) // 0012 
  fmt.Printf("Integer verb:  %09d\n", intNum) // 000000012 

	// ================= String Formatting Verbs ====================
	var txtStr = "Hello"
 
	// plain string 
  fmt.Printf("String verb: %s\n", txtStr) // Hello 
  
	// double quoted string 
	fmt.Printf("String verb: %q\n", txtStr) // "Hello"


	// right justified, width = 8
  fmt.Printf("String verb: %8s\n", txtStr) //    Hello

	// left justified, width = 8
  fmt.Printf("String verb: %-8s\n", txtStr) // Hello 

	// hex format 
  fmt.Printf("String verb: %x\n", txtStr) // 48656c6c6f

	// hex dump with spaces 
  fmt.Printf("String verb: % x\n", txtStr) // 48 65 6c 6c 6f


	// ============== Boolean Formatting Verbs ====================
	var trueBool = true
  var falseBool = false

  fmt.Printf("Boolean verb: %t\n", trueBool)
  fmt.Printf("Boolean verb: %t\n", falseBool)


	// ============== Float Formatting Verbs ====================
	var floatNum = 3.141

	// scientific notation 
  fmt.Printf("Float verb: %e\n", floatNum) // 3.141000e+00
  
	// decimal point 
	fmt.Printf("Float verb: %f\n", floatNum) // 3.141000

	// default width, precision 2
  fmt.Printf("Float verb: %.2f\n", floatNum) // 3.14

	// percision 2, width 5
  fmt.Printf("Float verb: %5.2f\n", floatNum) //    3.14

	// exponent as needed, only necessary digits
  fmt.Printf("Float verb: %g\n", floatNum) // 3.141
}