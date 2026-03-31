// Package algo provides generic algorithm utilities.
package algo

// BinarySearch returns the index of target in a sorted slice, or -1.
func BinarySearch[T ~int | ~float64 | ~string](sorted []T, target T) int {
	lo, hi := 0, len(sorted)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case sorted[mid] == target:
			return mid
		case sorted[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}

// LowerBound returns the first index where sorted[i] >= target.
func LowerBound[T ~int | ~float64 | ~string](sorted []T, target T) int {
	lo, hi := 0, len(sorted)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if sorted[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}
