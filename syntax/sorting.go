package syntax

/*
* Sorting is in-place in golang
* Custom sorting is much simpler in golang. We simply pass the customer comparator to the sorting method and voilà!
 */

import "sort"

// sorting a 1D array

func BasicSorting(someIntSlice []int) []int {
	sort.Ints(someIntSlice)
	return someIntSlice
}

// storing a 2D array

func Sort2D(some2DSlice [][]int) [][]int {

	/*
		This is equivalent of arr.sort(key = lambda x : x[0])
	*/

	// example  some2DSlice := [][]int{{3, 4}, {1, 5}, {2, 6}}

	// sorting each row of a 2d matrix
	for i := range len(some2DSlice) {
		sort.Ints(some2DSlice[i])
	}

	// sorting each row compared to each others first element (assumes that each row is already sorted)
	sort.Slice(some2DSlice, func(i, j int) bool {

		// This is saying, for two distinct elements, compare their first value for sorting
		return some2DSlice[i][0] < some2DSlice[j][0]
	})

	return some2DSlice

}

// custom comparator for objects

type People struct {
	Name string
	Age  int
}

func SortPeople(peoples []People) {

	sort.Slice(peoples, func(i, j int) bool {
		if peoples[i].Age == peoples[j].Age {
			return peoples[i].Name < peoples[j].Name
		}

		return peoples[i].Age < peoples[j].Age
	})
}
