//go:build !linux

package main

// The helper only runs on Linux nodes; other builds exist so tests compile anywhere.
func lockState(string) (func(), error) { return nil, errNode }
