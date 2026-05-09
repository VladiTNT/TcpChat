package main

func Drain[T any](channel <-chan T) []T {
	var items []T
loop:
	for {
		select {
		case item := <-channel:
			items = append(items, item)
		default:
			break loop
		}
	}
	return items
}
