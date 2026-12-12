package syntax

import "fmt"

/*
	Important note for maps : If we create a map without make, a nil map is generated with no memory allocation.
						      so when we try to add a key value pair to this nil map, we will get panic for null
							  pointer exception.
*/

// ********* maps *********

func GetRandomMap() map[int]string {

	// Creating a new map
	mp := make(map[int]string)
	mp[1] = "Hello"
	mp[2] = "World"
	mp[3] = "Protein"

	// checking if the value exists
	fmt.Println("before deletion of the key")
	fmt.Println(mp)
	value, exists := mp[3]
	println(value, exists)

	// deleting a key from map
	delete(mp, 3)

	fmt.Println("after deletion of the key")

	fmt.Println(mp)
	value, exists = mp[3]
	println(value, exists)

	return mp
}

// ********* sets *********

/*
	Important note for sets :

		* Golang does not have sets inbuilt, and we use map as a workaround
		* Sets are implemented using map[int]struct{}{}

		* map[int]nil --> illegal and not allowed
		* map[int]datatype such as map[int]int like  --> takes default value and occupies redundant extra space

		* map[int]struct{}{} --> struct{}{} takes no extra data ! Best!
*/

func GetRandomSet() map[int]struct{} {

	// creating a set
	set := make(map[int]struct{})

	// adding value to a set
	set[1] = struct{}{} // adding key to the set

	// checking if value exists in the set
	_, exists := set[1]

	print(exists)

	return set

}
