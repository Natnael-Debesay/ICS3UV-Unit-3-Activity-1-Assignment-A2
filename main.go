/*
 * Author Natnael Debesay
 * Version 1.0.0
 * Date 2025-11-11
 * Fileoverview This program calculates the length, width, and height of a cube.
 */

package main

import (
	"fmt"
	"math"
)

func main() {
	// initialize numbers as constants
	const VOLUME float64 = 1000

	// INPUT - none

	// PROCESS 
	// calculate the solution
	math.Cbrt(VOLUME)

	// OUTPUT
	// display the result
	fmt.Println("The length, width, and height of a cube with a volume of 1000 mm³ is ", math.Cbrt(VOLUME), "mm.")

	fmt.Println("\nDone.")
}
