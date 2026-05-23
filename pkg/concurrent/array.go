package concurrent

import "sync"

type ConcurrentArray[T any] struct {
	array []T
	mutex sync.Mutex
}
