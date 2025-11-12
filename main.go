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
	fmt.Println("The value of the length, width, and height of the cube are", math.Cbrt(VOLUME))

	fmt.Println("\nDone.")
}
