package main

import (
	"fmt"
	"sort"
)

type People struct {
	name string
	age  int
}

func main() {


	// sorting with customer comparator
	peoples := []People{}
	peoples = append(peoples, People{name: "Arjun", age: 2})
	peoples = append(peoples, People{name: "shubham", age: 26})
	sort.Slice(peoples, func(i, j int) bool {
		return peoples[i].age < peoples[j].age
	})

	fmt.Println(peoples)

	// sorting 2D mat
	// Lets assume each row of 2d matrix is already sorted and we want to sort these rows now based on the first value
	slice2d := [][]int{{99, 199, 299}, {1, 10, 45}, {500, 550, 600}}
	sort.Slice(slice2d, func (i, j int) bool {
		return slice2d[i][0] < slice2d[j][0]
	})


	// sorting each row of a 2d matrix
	for i := range len(slice2d) {
		sort.Ints(slice2d[i])
	}


}
