package response

func Success[T any](data T) StandardResponse[T] {
	return StandardResponse[T]{
		Status: "uccess",
		Data:   data,
	}
}
