// Package compat provides Go version detection for multi-version support.
package compat

import "runtime"

const (
	Go121 = 121
	Go122 = 122
	Go123 = 123
)

// GoVersion returns the current Go version as an integer (e.g., 122 for Go 1.22).
func GoVersion() int {
	v := runtime.Version()
	if len(v) < 5 {
		return 0
	}
	// parse "go1.22.1" -> 122
	major := 0
	minor := 0
	i := 2 // skip "go"
	for i < len(v) && v[i] >= '0' && v[i] <= '9' {
		major = major*10 + int(v[i]-'0')
		i++
	}
	if i < len(v) && v[i] == '.' {
		i++
	}
	for i < len(v) && v[i] >= '0' && v[i] <= '9' {
		minor = minor*10 + int(v[i]-'0')
		i++
	}
	return major*100 + minor
}
