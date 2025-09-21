package cards

// FavoriteCards returns a slice with the cards 2, 6 and 9 in that order.
func FavoriteCards() []int {
	return []int{2, 6, 9}
	// panic("Please implement the FavoriteCards function")
}

// GetItem retrieves an item from a slice at given position.
// If the index is out of range, we want it to return -1.
func GetItem(slice []int, index int) int {
	/*
		3, 5, 9 = length 3
		0, 1, 2 = indexes
	*/
	if index > -1 && index < len(slice) {
		return slice[index]
	}
	return -1
	// panic("Please implement the GetItem function")
}

// SetItem writes an item to a slice at given position overwriting an existing value.
// If the index is out of range the value needs to be appended.
func SetItem(slice []int, index, value int) []int {
	if index > -1 && index < len(slice) {
		slice[index] = value
	} else {
		slice = append(slice, value)
	}
	return slice
	// panic("Please implement the SetItem function")
}

// PrependItems adds an arbitrary number of values at the front of a slice.
func PrependItems(slice []int, values ...int) []int {
	return append([]int(values), slice...)
	// panic("Please implement the PrependItems function")
}

// RemoveItem removes an item from a slice by modifying the existing slice.
func RemoveItem(slice []int, index int) []int {
	if index > -1 && index < len(slice) {
		slice = append(slice[:index], slice[index+1:]...)
	}
	return slice
	// panic("Please implement the RemoveItem function")
}
