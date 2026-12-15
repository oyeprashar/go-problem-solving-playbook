package syntax

/*
	Pointers for slices :
		- When we don't need pointer to slice :
			When we want to modify the already present indicies, we do not need a pointer to change them. They will
			change no matter what. Headers are new when pointers are not used but thats okay in this case.

		- When do we need pointer to slice :
			We need pointer to slice when we want push or pop from it. This will change the header and since headers
			are new for slices passed without pointers, we need pointers to changed that original header so that the changes
			such as push or pop actually happens


	Pointers for structs :

		- without pointers : A new copy of struct is made and no changes will affect the no original struct instance
		- with pointers : Address is passed meaning no new copy is made and any changes will change the original struct instance
		- Accessing member variables : lets say we have pointer to an instance of a struct works perfectly
			we have a pointer to p but p.Name works just fine

	Pointers for Maps :
		- We do not need pointers for maps and it is modified and size increases/decreases in place for us



*/
