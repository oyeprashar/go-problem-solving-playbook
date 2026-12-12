package objectOriented

import "fmt"

// declaring a new struct

type Animal struct {
	Name  string
	Breed string
	Age   int
}

// since golang does not have a constructor for structs and most of the time we need to initialize things before we create
// an instance we use New method

func NewAnimal(name string, age int) *Animal {
	return &Animal{
		Name: name,
		Age:  age,
	}
}

// adding methods over this struct

func (a Animal) MakeSound() {
	fmt.Println("some sound was made")
}

// when we will call this method, the complier will automatically modify the
// the original object without creating any new copies. We do not need to pass
// the object or anything

func (a *Animal) UpdateAge(newAge int) {
	a.Age = newAge
}
