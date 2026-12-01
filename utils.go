package main

// get closest to n number that divides by ref
func roundTo(n, ref int) int {
	if m := n % ref; m > ref/2 {
		n += ref - m
	} else {
		n -= m
	}

	return n
}

// pass ONLY valid point coordinates
func pointByXY(x, y, size int) (int, int) {
	y /= size

	if y%2 == 0 {
		x -= size / 2
	}

	return y, x / size
}
