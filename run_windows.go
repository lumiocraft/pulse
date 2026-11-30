//go:build windows

package main

import "github.com/lumiocraft/lumio-pulse/internal/overlay"

func run(scale float64, selftest bool) error { return overlay.Run(version, scale, selftest) }
