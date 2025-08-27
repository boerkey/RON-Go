package helpers

import (
	"math"
	"ron/constants"
	"ron/enums"
	"ron/models"
	"ron/data"
)

func CalculateDistanceBetweenTwoRegions(region1, region2 models.Region) float64 {
	// Calculate Euclidean distance using Figma coordinates
	// This gives us pixel distance which we can convert to game distance units
	deltaX := region1.Left - region2.Left
	deltaY := region1.Top - region2.Top
	
	pixelDistance := math.Sqrt(deltaX*deltaX + deltaY*deltaY)
	
	// Convert pixel distance to game units
	// Assuming 1 pixel ≈ 1 km for simplicity (you can adjust this scale factor)
	gameDistance := pixelDistance * 1.0
	
	return gameDistance
}

// CalculateDistanceBetweenTwoCountries calculates distance between country centers
func CalculateDistanceBetweenTwoCountries(country1, country2 models.Country, isSeaDistance bool) float64 {
	// Calculate the center point of each country using their bounding box
	center1X := country1.Left + (country1.Width / 2)
	center1Y := country1.Top + (country1.Height / 2)
	
	center2X := country2.Left + (country2.Width / 2)
	center2Y := country2.Top + (country2.Height / 2)
	
	// Calculate Euclidean distance between centers
	deltaX := center1X - center2X
	deltaY := center1Y - center2Y
	
	pixelDistance := math.Sqrt(deltaX*deltaX + deltaY*deltaY)
	
	// Convert pixel distance to game units (1 pixel ≈ 1 km)
	gameDistance := pixelDistance * 1.0
	
	// Apply sea distance multiplier if needed
	if isSeaDistance {
		gameDistance *= constants.SeaDistanceMultiplier
	}
	
	return gameDistance
}

// GetCountryCenter returns the center coordinates of a country
func GetCountryCenter(country models.Country) (float64, float64) {
	centerX := country.Left + (country.Width / 2)
	centerY := country.Top + (country.Height / 2)
	return centerX, centerY
}

// canConnectByLand checks if two regions are direct neighbors by land
func canConnectByLand(region1, region2 models.Region) bool {
	if region1.ID == region2.ID {
		return true
	}
	
	// Check if region2 is a direct neighbor of region1
	for _, neighborID := range region1.NeighboringRegions {
		if int(neighborID) == region2.ID {
			return true
		}
	}
	
	return false
}

// canConnectBySea checks if two regions can connect by sea
func canConnectBySea(region1, region2 models.Region) bool {
	// Both regions must have sea access
	if !region1.HasSeaConnection || !region2.HasSeaConnection {
		return false
	}
	
	// Calculate land distance between regions
	dx := region1.Left - region2.Left
	dy := region1.Top - region2.Top
	landDistance := math.Sqrt(dx*dx + dy*dy)
	
	// Sea distance is approximately 1.2x the land distance
	seaDistance := landDistance * constants.SeaDistanceMultiplier
	
	// For now, we'll assume sea connection is possible if regions have sea access
	// The actual distance calculation can be retrieved using seaDistance if needed
	_ = seaDistance // Acknowledge the variable to avoid unused variable warning
	
	return true
}

func GetConnectionTypeBetweenTwoRegions(region1, region2 models.Region) []int {
	connectionTypes := []int{}
	
	// AIR connection is always possible between any two regions
	connectionTypes = append(connectionTypes, enums.Air)
	
	// LAND connection using enhanced pathfinding
	// We need all regions for pathfinding - this is a limitation of the current design
	// In a real implementation, you'd pass allRegions as a parameter or use a service
	
	if canConnectByLand(region1, region2) {
		connectionTypes = append(connectionTypes, enums.Land)
	}
	
	// SEA connection with enhanced logic
	if canConnectBySea(region1, region2) {
		connectionTypes = append(connectionTypes, enums.Sea)
	}
	
	return connectionTypes
}

func GetRegionsOfCountry(countryID int) []models.Region {
	regions := []models.Region{}
	for _, region := range data.Regions {
		if region.CountryID == countryID {
			regions = append(regions, region)
		}
	}
	return regions
}