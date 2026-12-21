package syntax

import "fmt"

func modifyInt(ans *int) {
	*ans = 2
}

// the data inside a slice can be modified without pointer but if we want to modify the size, we need pointer as
// we need to modify the original header to make the changes in place
func modifySlice(someSlice *[]int) {
	*someSlice = append(*someSlice, 123)
}

// map needs no pointer to be modified in place
func modifyMap(someMap map[int]int) {
	someMap[100] = 200
}

func ModificationCaller() {

	var ans int
	modifyInt(&ans)
	fmt.Println("the ans variable is :", ans)

	someSlice := []int{}
	modifySlice(&someSlice)
	fmt.Println("the slice is now :", someSlice)

	someMap := make(map[int]int)
	modifyMap(someMap)
	fmt.Println("the map is now :", someMap)
}
