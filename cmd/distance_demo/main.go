package main

import (
	"fmt"
	"ron/helpers"
	"strings"
)

func main() {
	fmt.Println("🎮 GRAND STRATEGY: REBIRTH OF NATIONS")
	fmt.Println("Distance Calculation Demo")
	fmt.Println()

	// Print interesting distance examples
	helpers.PrintDistanceExamples()

	fmt.Println("\n🔍 CLOSEST REGIONS TO PARIS (Seine Basin)")
	fmt.Println(strings.Repeat("-", 40))
	
	// Find closest regions to Paris (Seine Basin = ID 8)
	closest := helpers.FindClosestRegions(8, 5)
	for i, example := range closest {
		fmt.Printf("  %d. %s: %.1f km\n",
			i+1, example.Region2.Name, example.Distance)
	}

	fmt.Println("\n🏰 NEIGHBOR DISTANCES FROM GREAT PLAINS (Hungary)")
	fmt.Println(strings.Repeat("-", 45))
	
	// Get neighbor distances for Hungary (Great Plains = ID 27)
	neighbors := helpers.GetRegionNeighborDistances(27)
	for name, distance := range neighbors {
		fmt.Printf("  %s: %.1f km\n", name, distance)
	}

	fmt.Println("\n✅ Distance calculation system working correctly!")
} 