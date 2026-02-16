package sliceutil

// Filter returns a new slice containing only elements that satisfy the predicate
func Filter[T any](items []T, predicate func(T) bool) []T {
	var filtered []T
	for _, item := range items {
		if predicate(item) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// Map transforms each element in the slice using the provided function
func Map[T any, U any](items []T, transform func(T) U) []U {
	mapped := make([]U, len(items))
	for i, item := range items {
		mapped[i] = transform(item)
	}
	return mapped
}
