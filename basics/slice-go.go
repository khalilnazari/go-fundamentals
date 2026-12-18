package utils

import "fmt"

func goSlice() {
	// ====================== create slice =========================
	// slice syntax: myslice :=[]int{}
	myslice := []int{10, 20, 30, 40}

	myslice_len := len(myslice) // lengnth
	myslice_cap := cap(myslice) // capacity

	fmt.Println(myslice)
	fmt.Println("myslice len: ", myslice_len)
	fmt.Println("myslice cap: ", myslice_cap)

	myslice2 := []string{"Go", "Slices", "Are", "Powerful"}
	fmt.Println(myslice2)
	fmt.Println("myslice2 len : ", len(myslice2))
	fmt.Println("myslice2 cap : ", cap(myslice2))

	// create slice from array
	// syntax: slice_from_array := [length]datatype{values}
	arr1 := [6]int{11, 22, 33, 44, 55, 66}
	slice_from_array := arr1[2:5]
	fmt.Println(slice_from_array, len(slice_from_array), cap(slice_from_array))

	// create slice with make()
	slice_make = make([]type, length, capacity)
	slice_make := make([]int, 5, 10)
	fmt.Println("slice by make: ", slice_make) // [0 0 0 0 0]

	// access array/slice element
	prices := []int{10, 2, 3, 4}
	fmt.Println(prices[0]) // 10
	fmt.Println(prices[2]) // 3

	// ====================== modify array/slice ement ======================
	// change an element
	prices[2] = 500
	fmt.Println(prices) // [10 2 500 4]

	// append new element att the end of array
	prices = append(prices, 200)
	prices = append(prices, 300, 400)
	fmt.Println(prices)

	// append one slice to antoher slice
	price1 := []int{1000, 1200}
	prices = append(prices, price1...)
	fmt.Println(prices)

	// change length of array
	prices = prices[1:3]
	fmt.Println("arry length: ", prices, len(prices)) // leng = 2

	prices = append(prices, 60, 70, 80) // len = 5
	fmt.Println("arry length: ", prices, len(prices))

	// insert at Specific Index (slices.Insert)
	prices = slices.Insert(prices, 3, 300) //

	// prepend to Beginning (slices.Insert or append)
	prices = slices.Insert(prices, 0, 200) //

	// delete elemenet at index
	syntax: slices.Delete(array, start-index included, end-index exlcuded)
	fmt.Println("Before delete: ", prices)
	prices = slices.Delete(prices, 1, 2) //

	// delete first element
	prices = slices.Delete(prices, 0, 1)
	// or
	prices = prices[1:]

	// delete last element
	prices = prices[:len(prices)-1]
	// fmt.Println(prices)

	// Delete by condition
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	nums = slices.DeleteFunc(nums, func(n int) bool {
		return n%2 == 0
	}) // remove even numbers

	// Resets all elements in the slice back to their zero values without changing its length.
	clear(nums) //  [0 0 0 0 0]
	fmt.Println(nums)

	// ============================ Searching, Sorting & Transforming =============================
	// check if an element exist
	isElementExist := slices.Contains(nums, 5) // flase
	isElementExist := slices.Contains(nums, 4) // true
	fmt.Println("isElementExist: ", isElementExist)


	// Find Element Index (slices.Index)
	isIndex := slices.Index(nums, 3) // 1 = exist
	isIndex := slices.Index(nums, 30) // -1 = does not exist
	fmt.Println("isIndex: ", isIndex)

	// sort slices
	sort_array := []int{6, 3, 4, 9, 1, 2, 0}
	slices.Sort(sort_array) // [0 1 2 3 4 6 9]
	// fmt.Println(sort_array)

	// reverse array
	slices.Reverse(sort_array) // [9 6 4 3 2 1 0]
	// fmt.Println(sort_array)

	// clone / deep clone slice
	nums_array := []int{1, 2, 3}
	fmt.Println("original array: ", nums_array)
	nums_array_copy := slices.Clone(nums_array)

	nums_array = append(nums_array, 100)
	fmt.Println("original array with append: ", nums_array)
	fmt.Println("clone of array ", nums_array_copy)
}
