// Package bridgesync is a synthetic stand-in for an exported package of a Go module.
package bridgesync

// Name returns the package name.
func Name() string { return "bridgesync" }
// Add is a synthetic function added after the first tags.
func Add(a, b int) int { return a + b }
