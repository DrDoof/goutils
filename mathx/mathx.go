// Package mathx provides optimized math utilities with memoization.
package mathx

import "sync"

var (
	factCache sync.Map
	once      sync.Once
)

// Init initializes the mathx subsystem.
func Init() {
	once.Do(func() {
		// pre-compute common factorials
		for i := 0; i <= 20; i++ {
			factCache.Store(i, factorial(i))
		}
	})
}

// MemoizedFactorial returns n! using cached values when available.
func MemoizedFactorial(n int) int {
	if v, ok := factCache.Load(n); ok {
		return v.(int)
	}
	result := factorial(n)
	factCache.Store(n, result)
	return result
}

func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}
