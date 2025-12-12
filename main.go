/*
 * Author: Rabira Motuma
 * Version: 1.0.0
 * Date: 2025-12-05
 * Fileoverview: This program helps customer with car price info.
 */

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// constants
  const YES string = "Yes"
  const BASE_PRICE float64 = 25000
  const HST float64 = 0.13

	// variables
	var seatsString string
  var navString string
  var warrantyString string
  var seatsPrice float64
  var navPrice float64
  var warrantyPrice float64
  var preTaxPrice float64
  var tax float64
  var finalPrice float64

	reader := bufio.NewReader(os.Stdin)

	// inputs
	fmt.Print("Would you like seat warmers? ")
	seatsString, _ = reader.ReadString('\n')
	seatsString = strings.TrimSpace(seatsString)

	fmt.Print("Would you like a navigation system? ")
	navString, _ = reader.ReadString('\n')
	navString = strings.TrimSpace(navString)

	fmt.Print("Would you like a 5-year extended warranty? ")
	warrantyString, _ = reader.ReadString('\n')
	warrantyString = strings.TrimSpace(warrantyString)

	// if statements
	if strings.ToLower(seatsString) == strings.ToLower(YES) {
		seatsPrice = 500
	} else {
		seatsPrice = 0
	}
	if strings.ToLower(navString) == strings.ToLower(YES) {
		navPrice = 1000
	} else {
		navPrice = 0
	}
	if strings.ToLower(warrantyString) == strings.ToLower(YES) {
		warrantyPrice = 2500
	} else {
		warrantyPrice = 0
	}

	// process
	preTaxPrice = (BASE_PRICE+seatsPrice+navPrice+warrantyPrice)
	tax = (preTaxPrice*HST)
	finalPrice = (preTaxPrice+tax)

	// outputs
	fmt.Println()
	fmt.Printf("%-10s %25.2f\n", "Base Price", BASE_PRICE)
	fmt.Printf("%-10s %15.2f\n", "Heated leather seats", seatsPrice)
	fmt.Printf("%-10s %18.2f\n", "Navigation System", navPrice)
	fmt.Printf("%-10s %11.2f\n", "5-Year extended warranty", warrantyPrice)
	fmt.Printf("%-10s %25.2f\n", "13% Taxes", tax)
	fmt.Printf("%-10s %18.2f\n", "Final cost of car", finalPrice)

	fmt.Println("\nDone.")
}
