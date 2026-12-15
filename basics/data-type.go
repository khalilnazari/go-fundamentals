package utils

import "fmt"

func dataTypeGo() {

	// =================================== four data types in go ===================================
	var a bool = true 
	var b int = 3
	var c float32 = 3.12
	var d string = "hello world"
	fmt.Println(a, b, c, d)



	// =================================== integer ===================================
	var i1 int = 21
	var i2 = 15
	var i3 int 
	i4 := 14
	fmt.Println(i1, i2, i3, i4) // 21 15 0 14

	// int :  Depends on platform: 32 bits in 32 bit systems and 64 bit in 64 bit systems

	// int8 : 8 bits/1 byte	-128 to 127
	var int8_num int8 = 100 // 1000 error 

	// int16 : 16 bits/2 byte 
	var int16_num int16 = 10000 // 1000000 error
	
	// int32 : 32 bits/4 byte 
	var int32_num int32 = 1000000000 // 10000000000 error

	// int64 : 64 bits/8 byte 
	var int64_num int64 = 1000000000000000000 // 10000000000000000000 error 
	fmt.Println(int8_num, int16_num, int32_num, int64_num)

	// unsigned / non-negative integer 
	var uint8_num uint8 = 100 // -100 error 
	var uint16_num uint16 = 10000 // -10000 error
	var uint32_num uint32 = 1000000000 // -1000000000 error
	var uint64_num uint64 = 1000000000000000000 // -1000000000000000000 error 
	fmt.Println(uint8_num, uint16_num, uint32_num, uint64_num)



	// =================================== float =================================== 
	// float32 : 32 bits 
	var float32_num float32 = 3.4e+38 // 3.4e+39 error 

	// float64 : 64 bits 
	var float64_num float64 = 1.7e+308 // 1.7e+309 error 
	fmt.Println(float32_num, float64_num)

	// Tip: The default type for float is float64. If you do not specify a type, the type will be float64.

	
	
	// =================================== string ===================================
	var string_char string = "A"
	var string_str string = "Hello world"
	short_string := "hello world"
	fmt.Println(string_char, string_str, short_string)



	// =================================== boolean ===================================
	var b1 bool = true 
	var b2 = true 
	var b3 bool 
	b4 := true 

	fmt.Println(b1, b2, b3, b4) // true true false true
}