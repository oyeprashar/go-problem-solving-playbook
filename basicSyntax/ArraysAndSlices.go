package basicSyntax

import "fmt"

/*
* An array has a fixed size.
* A slice, on the other hand, is a dynamically-sized, flexible view into the elements of an array.
* In practice, slices are much more common than arrays.
 */

func GetSomeArray() [10]int {

	// this will be initialised with default values for datatypes
	var arr [10]int // The size of the array is fixed to 10
	fmt.Println("Array was initialised with default datatype int value 0 :", arr)
	arr[5] = 891
	fmt.Println("we updated the value at index 5 :", arr)
	return arr
}

func GetSomeSlice() []int {

	someSlice := make([]int, 10)
	fmt.Println(someSlice)
	slice := []int{1, 2, 3}

	/*
		cap(slice) -> the capacity after which more allocation is needed
		len(slice) -> the number of elements in the slice
	*/

	fmt.Println("capacity is :", cap(slice), "and len is :", len(slice))

	// Appending

	// Appending a new element at the end
	slice = append(slice, 23)
	slice = append(slice, 32)

	// Appending new element at the start
	// the first argument is a new slice with element at index 0
	// the second argument is the  old slice that will get added to its end
	slice = append([]int{0}, slice...)

	// Removing
	// Slicing is TC : O(1) operation
	// Space is O(1) as well since only this new information of where the slice starts and end
	//	is stored which is constant. We DO NOT CREATE new slice with new memory allocation

	startIndex := 2
	endIndex := 5

	// [0 1 2 3 23 32]
	slice = slice[startIndex:endIndex] // [2 3 23] <-- the end index is not included like python

	// simulating pop() using this

	slice = slice[:len(slice)-1]

	return slice

}
