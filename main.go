/**
 * @author Daren Ileleji
 * @versopn 1.0.0
 * @date 2025-11-20
 * @fileoverview This program will demonstarte if statments for various scenarios
 */

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	// Variables
	const MIN_WEIGHT float64 = 77.0
	const MAX_WEIGHT float64 = 105.0

	var contestant string = ""
	var contestantNumber float64 = 0.0

	// New Reader
	reader := bufio.NewReader(os.Stdin)

	// INPUT (Statements)
	fmt.Print("How much do you weigh (in kgs)? ")
	contestant, _ = reader.ReadString('\n')
	contestant = strings.TrimSpace(contestant)
	contestantNumber, _ = strconv.ParseFloat(contestant, 64)

	// PROCESSING (Calculations)
	if contestantNumber > MIN_WEIGHT && contestantNumber < MAX_WEIGHT {
		fmt.Println("You are allowed to enter this contest.")
	} else {
		fmt.Println("You can not enter the contest as you do not fit the weight range.")
	}

	fmt.Println("\nDone.")
}
