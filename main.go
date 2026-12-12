package main

import (
	"fmt"
	"go-problem-solving-playbook/basicSyntax"
)

func main() {
	fmt.Println("********* Executing the main file *********")
	arr := basicSyntax.GetSomeArray()
	fmt.Println("printing the array", arr)

	slice := basicSyntax.GetSomeSlice()

	fmt.Println("printing the slice", slice)

}
