/**
 * @author Daren Ileleji
 * @versopn 1.0.0
 * @date 2025-11-20
 * @fileoverview This program will demonstarte if statments for various scenarios
 */


// Variables
const MIN_WEIGHT: number = 77.0;
const MAX_WEIGHT: number = 105.0;

let contestant: string = "";
let contestantNumber: number = 0;

// INPUT (Statements)
contestant = prompt("How much do you weight (in kgs) ?") || "0";
contestantNumber = parseInt(contestant);

// PROCESSING (Calculations)
if (contestantNumber > MIN_WEIGHT && contestantNumber < MAX_WEIGHT) {
  console.log("You are allowed to enter this contest.")
} else {
  console.log("You can not enter the contest as you do not fit the weight range.")
}

console.log("\nDone.")