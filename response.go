package golem

// Response contains the normalized command and typed data.
type Response[T any] struct {
	Command string
	Data    T
}
