package sliceutil

// Contains checks whether the target value exists in the slice
func Contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// Unique returns a new slice with duplicate values removed
func Unique[T comparable](items []T) []T {
	seen := make(map[T]bool)
	var uniqueItems []T
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			uniqueItems = append(uniqueItems, item)
		}
	}
	return uniqueItems
}
