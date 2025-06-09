package main

import (
	"fmt"
	"ron/helpers"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("🗺️ REBIRTH OF NATIONS - COUNTRY DISTANCE CALCULATOR")
	fmt.Println(strings.Repeat("=", 55))
	fmt.Println()

	// Show all country distance examples
	helpers.PrintCountryDistanceExamples()
	fmt.Println()

	// Show country centers
	helpers.PrintCountryCenters()
	fmt.Println()

	// Interactive mode for finding closest countries
	fmt.Println("🔍 FIND CLOSEST COUNTRIES")
	fmt.Println(strings.Repeat("-", 25))
	fmt.Println("Enter a country ID (1-10) to find its closest neighbors:")
	fmt.Println("  1: Solar Dominion of Pyrenia")
	fmt.Println("  2: Gallic-Cantabrian Republic")
	fmt.Println("  3: Northern Gallic Federation")
	fmt.Println("  4: Rhine Confederation")
	fmt.Println("  5: Britannic Union")
	fmt.Println("  6: Nordic Maritime Union")
	fmt.Println("  7: Scandinavian Federation")
	fmt.Println("  8: Vistula Commonwealth")
	fmt.Println("  9: Carpathian League")
	fmt.Println("  10: Pannonian Federation")
	fmt.Println()

	var input string
	fmt.Print("Enter country ID (or 'exit' to quit): ")
	fmt.Scanln(&input)

	if input == "exit" {
		fmt.Println("Goodbye!")
		return
	}

	countryID, err := strconv.Atoi(input)
	if err != nil || countryID < 1 || countryID > 10 {
		fmt.Println("Invalid country ID. Please enter a number between 1 and 10.")
		return
	}

	// Find closest countries
	closest := helpers.FindClosestCountries(countryID, 3)
	if len(closest) > 0 {
		fmt.Printf("\n🎯 3 Closest countries to %s:\n", closest[0].Country1.Name)
		fmt.Println(strings.Repeat("-", 35))
		for i, example := range closest {
			fmt.Printf("  %d. %s: %.1f km\n", i+1, example.Country2.Name, example.Distance)
		}
	} else {
		fmt.Println("Country not found.")
	}

	fmt.Println("\n📊 Complete distance statistics:")
	distances := helpers.GetAllCountryDistances()
	fmt.Printf("  Total country pairs: %d\n", len(distances))

	// Find min and max from all distances
	var minDist, maxDist float64 = 999999, 0
	var minPair, maxPair string
	var totalDist float64

	for pair, dist := range distances {
		if dist < minDist {
			minDist = dist
			minPair = pair
		}
		if dist > maxDist {
			maxDist = dist
			maxPair = pair
		}
		totalDist += dist
	}

	avgDist := totalDist / float64(len(distances))

	fmt.Printf("  Shortest distance: %.1f km (%s)\n", minDist, minPair)
	fmt.Printf("  Longest distance:  %.1f km (%s)\n", maxDist, maxPair)
	fmt.Printf("  Average distance:  %.1f km\n", avgDist)
} 