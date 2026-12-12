package syntax

/*
	Array

		* When we pass by value, the entire array is copied taking new memory
		* Pass by reference sends the same memory for the entire array

	Slice

		* Slice contains something known as headers
		* These headers contain data about capacity and len of the slice
		* When we pass why value, same memory is sent to that method for slice but headers are copied
		* So if we modify the elements of the slice, actual slice will be modified
		* However, since headers were copied, if we add or remove the original slice, it will not be affected/modified
		* So if the operation is going to modify the size of the slice, we need to sent is using reference/pointer.
*/
