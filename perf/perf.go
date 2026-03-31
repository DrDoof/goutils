// Package perf provides performance monitoring and profiling utilities.
package perf

import "runtime"

// Stats returns current memory and GC statistics.
func Stats() runtime.MemStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m
}
