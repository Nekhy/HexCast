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
