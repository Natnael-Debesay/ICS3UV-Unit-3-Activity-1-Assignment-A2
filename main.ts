/**
 * @author Natnael Debesay
 * @version 1.0.0
 * @date 2025-11-11
 * @fileoverview This program calculates the length, width, and height of a cube.
 */

// initialize numbers
const VOLUME: number = 1000;

// INPUT - none

// PROCESS
// calculate the sum
let answer: number = Math.cbrt(VOLUME)

// OUTPUT
// display the result
console.log(
  "The length, width, and height of a cube with a volume of 1000 mm³ is " + Math.cbrt(VOLUME), " mm. "
);

console.log("\nDone.");
