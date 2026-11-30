//go:build windows

package main

import "github.com/botyoiu852/lumio-pulse/internal/overlay"

func run(scale float64, selftest bool) error { return overlay.Run(version, scale, selftest) }
