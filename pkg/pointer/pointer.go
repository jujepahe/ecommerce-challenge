package pointer

// Pointer return a pointer of the input type. Could be deleted when updating to 1.26.
func Pointer[T any](v T) *T {
	return &v
}
