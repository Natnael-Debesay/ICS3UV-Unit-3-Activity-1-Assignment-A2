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
  "The values of the length, width, and height of the cube are " + Math.cbrt(VOLUME) 
);

console.log("\nDone.");
