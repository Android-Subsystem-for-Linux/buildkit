//go:build !linux || android

package resources

func isCgroup2() bool {
	return false
}
