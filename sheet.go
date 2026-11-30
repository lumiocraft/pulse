package main

import "github.com/botyoiu852/lumio-pulse/internal/beat"

func beatOut(i int) beat.Output {
	return beat.Output{Level: 0.8, Playing: true, Beat: i%14 == 0, Strong: i%28 == 0, BPM: 128}
}
