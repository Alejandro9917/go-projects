package main

import "fmt"

const ovenTime = 40

func RemainingOvenTime(actual int) int {
	var result int
	result = ovenTime - actual
	return result
}

func PreparationTime(numberOfLayers int) int {
	var result int
	result = numberOfLayers * 2
	return result
}

func ElapseTime(numberOfLayers int, actualMinutesInOven int) int {
	var result int
	result = (numberOfLayers * 2) + actualMinutesInOven
	return result
}

func main() {
	fmt.Println(RemainingOvenTime(30))
	fmt.Println(PreparationTime(2))
	fmt.Println(ElapseTime(3, 20))
}
