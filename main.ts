/**
 * @author Rabira Motuma
 * @version 1.0.0
 * @date 2025-12-05
 * @fileoverview This program helps customer with car price info.
 */

// constants
const YES: string = "Yes";
const BASE_PRICE: number = 25000;
const HST: number = 0.13;

// variables
let seatsString: string;
let navString: string;
let warrantyString: string;
let seatsPrice: number;
let navPrice: number;
let warrantyPrice: number;
let preTaxPrice: number;
let tax: number;
let finalPrice: number;

// inputs
seatsString = prompt("Would you like seat warmers?") || "0";
navString = prompt("Would you like a navigation system?") || "0";
warrantyString = prompt("Would you like a 5-year extended warranty?") || "0";

// if statements
if (seatsString.toLowerCase() == YES.toLowerCase()) {
  seatsPrice = 500;
} else {
  seatsPrice = 0;
} if (navString.toLowerCase() == YES.toLowerCase()) {
  navPrice = 1000;
} else {
  navPrice = 0;
} if (warrantyString.toLowerCase() == YES.toLowerCase()) {
  warrantyPrice = 2500;
} else {
  warrantyPrice = 0;
}

// process
preTaxPrice = (BASE_PRICE + seatsPrice + navPrice + warrantyPrice);
tax = (preTaxPrice * HST);
finalPrice = (preTaxPrice + tax)

// output
console.log("\n")
console.log(`${"Base Price".padEnd(10)} ${BASE_PRICE.toFixed(2).padStart(25)}`);
console.log(`${"Navigation System".padEnd(10)} ${navPrice.toFixed(2).padStart(18)}`);
console.log(`${"Heated leather seats".padEnd(10)} ${seatsPrice.toFixed(2).padStart(15)}`);
console.log(`${"5-Year extended warranty".padEnd(10)} ${warrantyPrice.toFixed(2).padStart(11)}`);
console.log(`${"13% Taxes".padEnd(10)} ${tax.toFixed(2).padStart(25)}`);
console.log(`${"Final cost of car".padEnd(10)} ${finalPrice.toFixed(2).padStart(18)}`);

console.log("\nDone.")
