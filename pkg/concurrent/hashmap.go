package concurrent

import "sync"

type ConcurrentHashMap[K comparable, V any] struct {
	hashmap map[K]V
	mutex   sync.Mutex
}
