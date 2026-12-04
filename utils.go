package main

import (
	"math"
)

type Position struct {
	X float32
	Y float32
}

// get closest to n number that divides by ref
func roundTo(n, ref int) int {
	if m := n % ref; m > ref/2 {
		n += ref - m
	} else {
		n -= m
	}

	return n
}

func roundToTenX(x float32) float32 {
	f := float64(x)
	if int64(math.Abs(f))%10 == 5 {
		return x
	}
	return float32(math.Round(f/10) * 10)
}

func roundToY(n float32) float32 {
	return float32(math.Round(float64(n)/40) * 40)
}

func roundCoords(x, y float32) (float32, float32) {
	return roundToTenX(x), roundToY(y)
}

func isLineShort(y float32) bool {
	if int(y/40)%2 == 0 {
		return true
	} else {
		return false
	}
}
