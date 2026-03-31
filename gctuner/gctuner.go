// Package gctuner provides GC pressure monitoring and tuning.
package gctuner

import (
	"log"
	"runtime"
	"runtime/debug"
	"time"
)

// Start begins periodic GC stats logging.
func Start() {
	go func() {
		for range time.Tick(30 * time.Second) {
			var stats debug.GCStats
			debug.ReadGCStats(&stats)
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			log.Printf("gc: cycles=%d pause_total=%v heap=%dMB", stats.NumGC, stats.PauseTotal, m.HeapAlloc/1024/1024)
		}
	}()
}
