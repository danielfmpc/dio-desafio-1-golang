package main

import "fmt"

func main() {
	boilingPoint := 373.15
	celsius := convertKelvinToCelsius(boilingPoint)
	fmt.Printf("Boiling Point in Celsius is %.2f", celsius)
}

func convertKelvinToCelsius(degreekelvin float64) float64 {
	return degreekelvin - 273.15
}
