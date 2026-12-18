//go:build !windows

package app

func undecorate(handle uintptr) {}

func installDeskDragSnap(*desk) {}
