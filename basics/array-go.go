package utils

import "fmt"

func goArray (){
	// array syntax: 
	// var arr = [length]datatype{values}
	// arr := [length]datatype{values}
	// var arr = [...]datatype{values}
	// arr := [...]datatype{values}

	var arr_num = [5] int {1, 2, 3, 4, 5} // [1 2 3 4 5]
	arr_num2 := [...] int {1, 2, 3}
	var arr_str = [3] string {"one", "two", "three"} // [one two three]
	arr_str2 := [...] string {"hello", "world"}

	fmt.Println(arr_num, arr_num2, arr_str, arr_str2)

	// access array element 
	fmt.Println("array element: ", arr_num[2])
	fmt.Println("array element: ", arr_str2[0])


	// change array element 
	arr_num[2] = 2300
	fmt.Println("array element: ", arr_num[2])


	// initialization 
	arr1 := [5]int{} // not initialized array 
	arr2 := [5]int{1, 2} // partially initialized array 
	arr3 := [5]int{1, 2, 3, 4, 5} // fully initialized array 
	fmt.Println(arr1, arr2, arr3)

	arr4 := [5]int{1:10, 3: 200}
	fmt.Println(arr4) // [0 10 0 200 0]


	// array length 
	fmt.Println("array length: ", len(arr1))


	// loop array 
	for i := 0; i< len(arr3); i++ {
		fmt.Println(arr3[i])
	}

	for index, value := range arr3 {
		fmt.Println(index, value)
	}


	// compare array 
	var isEqual bool = (arr1 == arr2)
	fmt.Println(isEqual)


	// copy array 
	copyArr := arr3
	fmt.Println("copyArr: ", copyArr)

	// slice an array 
	sliceArr := arr3[1:5]
	fmt.Println("array slice: ", sliceArr)

	// mutli-dimentional array 
	mdArray := [2][2]int{{1, 2}, {3, 4}}
	fmt.Println("multi-dimentional array: ", mdArray)
}