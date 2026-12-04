package lists

import "math"

// Erwartet eine Liste von Zahlen und gibt das Minimum zurück.
// Wenn die Liste leer ist, wird 0 zurückgegeben.
// ZUSATZBEDINGUNG: Diese Funktion darf keine Schleife verwenden.

var min int = math.MaxInt64

func MinListRecursive(nums []int) int {

	/*	if len(nums) == 0 {
			return 0
		}
		if nums[len(nums)-1] < min {
			min = nums[len(nums)-1]
		}
		if len(nums) == 1 {
			return min
		} if len(nums[1:len(nums)-1]) {
			min == 1
		}	return MinListRecursive(nums[:len(nums)-1]) */
	return 0
}

// REMARKS
// - Diese Funktion nennt man "rekursiv".
// - Rekursion ist ein größeres Thema, das in der Vorlesung separat behandelt wird.
//   Um die Denkweise frühzeitig zu üben, gibt es aber gelegentlich auch vorab Aufgaben dazu.
