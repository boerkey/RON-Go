package helpers_test

import (
	"ron/data"
	"ron/enums"
	"ron/helpers"
	"ron/models"
	"testing"
)

// Helper function to get a region by ID
func getRegionByID(regions []models.Region, id int) *models.Region {
	for _, region := range regions {
		if region.ID == id {
			return &region
		}
	}
	return nil
}



func TestGetConnectionTypeBetweenTwoRegions(t *testing.T) {
	regions := data.Regions
	
	testCases := []struct {
		name             string
		region1ID        int
		region2ID        int
		expectedTypes    []int
		description      string
	}{
		{
			name:          "Direct neighbors with land connection",
			region1ID:     1, // Northern Portugal
			region2ID:     2, // Central Portugal  
			expectedTypes: []int{enums.Air, enums.Land, enums.Sea}, // Both have sea access
			description:   "Adjacent regions, both coastal",
		},
		{
			name:          "Direct neighbors, both inland",
			region1ID:     5, // Central Spain (inland)
			region2ID:     6, // Eastern Spain (also inland)
			expectedTypes: []int{enums.Air, enums.Land}, // Both inland and adjacent
			description:   "Adjacent regions, both inland",
		},
		{
			name:          "Non-adjacent regions (no direct land connection)",
			region1ID:     1, // Northern Portugal
			region2ID:     5, // Central Spain
			expectedTypes: []int{enums.Air}, // Not direct neighbors, so only air connection
			description:   "Non-adjacent regions with no direct land connection",
		},
		{
			name:          "Distant regions with sea access",
			region1ID:     1,  // Northern Portugal (coastal)
			region2ID:     15, // Scotland (coastal)
			expectedTypes: []int{enums.Air, enums.Sea}, // Both coastal but not adjacent
			description:   "Non-adjacent regions, both coastal",
		},
		{
			name:          "Very distant coastal regions (different continents)",
			region1ID:     1,  // Northern Portugal (coastal)
			region2ID:     96, // Primorye Coast (Far East, coastal)
			expectedTypes: []int{enums.Air}, // Too far for sea connection
			description:   "Very distant coastal regions should only connect by air",
		},
		{
			name:          "Distant inland regions (Central Spain to Northern Germany)",
			region1ID:     5,  // Central Spain (inland)
			region2ID:     12, // Northern Germany (inland)
			expectedTypes: []int{enums.Air}, // May not have direct land path due to geographic barriers
			description:   "Distant inland regions - may be separated by geographic features",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			region1 := getRegionByID(regions, tc.region1ID)
			region2 := getRegionByID(regions, tc.region2ID)
			
			if region1 == nil || region2 == nil {
				t.Fatalf("Could not find regions with IDs %d or %d", tc.region1ID, tc.region2ID)
			}
			
			result := helpers.GetConnectionTypeBetweenTwoRegions(*region1, *region2)
			
			// Check if we have the expected number of connection types
			if len(result) != len(tc.expectedTypes) {
				t.Errorf("Expected %d connection types, got %d. Expected: %v, Got: %v", 
					len(tc.expectedTypes), len(result), tc.expectedTypes, result)
				return
			}
			
			// Check if all expected types are present
			for _, expectedType := range tc.expectedTypes {
				found := false
				for _, resultType := range result {
					if resultType == expectedType {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected connection type %d not found in result %v", expectedType, result)
				}
			}
			
			t.Logf("%s: Region %d (%s) -> Region %d (%s) | %s -> Found connection types: %v", 
				tc.name, region1.ID, region1.Name, region2.ID, region2.Name, tc.description, result)
		})
	}
}

func TestGetConnectionTypesSymmetry(t *testing.T) {
	regions := data.Regions
	
	region1 := getRegionByID(regions, 1) // Northern Portugal
	region2 := getRegionByID(regions, 2) // Central Portugal
	
	if region1 == nil || region2 == nil {
		t.Fatal("Could not find required regions for symmetry testing")
	}
	
	types1to2 := helpers.GetConnectionTypeBetweenTwoRegions(*region1, *region2)
	types2to1 := helpers.GetConnectionTypeBetweenTwoRegions(*region2, *region1)
	
	if len(types1to2) != len(types2to1) {
		t.Errorf("Connection types not symmetric. %s->%s: %v, %s->%s: %v", 
			region1.Name, region2.Name, types1to2, region2.Name, region1.Name, types2to1)
		return
	}
	
	// Check if both slices contain the same elements
	for _, type1 := range types1to2 {
		found := false
		for _, type2 := range types2to1 {
			if type1 == type2 {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Connection types not symmetric. %s->%s: %v, %s->%s: %v", 
				region1.Name, region2.Name, types1to2, region2.Name, region1.Name, types2to1)
		}
	}
	
	t.Logf("Connection types are symmetric between %s and %s: %v", 
		region1.Name, region2.Name, types1to2)
}

// Land pathfinding functionality is tested through the main GetConnectionTypeBetweenTwoRegions function
// since canConnectByLand is not exported from the helpers package

// Test with various region combinations to ensure robustness
func TestConnectionTypesWithVariousRegions(t *testing.T) {
	regions := data.Regions
	
	// Get some coastal and inland regions for comprehensive testing
	var coastalRegionIDs, inlandRegionIDs []int
	for _, region := range regions {
		if region.HasSeaConnection && len(coastalRegionIDs) < 3 {
			coastalRegionIDs = append(coastalRegionIDs, region.ID)
		}
		if !region.HasSeaConnection && len(inlandRegionIDs) < 3 {
			inlandRegionIDs = append(inlandRegionIDs, region.ID)
		}
		if len(coastalRegionIDs) >= 3 && len(inlandRegionIDs) >= 3 {
			break
		}
	}
	
	if len(coastalRegionIDs) < 3 || len(inlandRegionIDs) < 3 {
		t.Fatal("Could not find enough coastal and inland regions for comprehensive testing")
	}
	
	coastal1 := getRegionByID(regions, coastalRegionIDs[0])
	coastal2 := getRegionByID(regions, coastalRegionIDs[1])
	inland1 := getRegionByID(regions, inlandRegionIDs[0])
	inland2 := getRegionByID(regions, inlandRegionIDs[1])
	
	// Test coastal to coastal
	result := helpers.GetConnectionTypeBetweenTwoRegions(*coastal1, *coastal2)
	t.Logf("Coastal to coastal (Region %d: %s -> Region %d: %s): %v", 
		coastal1.ID, coastal1.Name, coastal2.ID, coastal2.Name, result)
	
	// Should have at least Air
	hasAir := false
	for _, connType := range result {
		if connType == enums.Air {
			hasAir = true
			break
		}
	}
	if !hasAir {
		t.Error("Coastal to coastal connection should always have Air connection")
	}
	
	// Test inland to inland
	result = helpers.GetConnectionTypeBetweenTwoRegions(*inland1, *inland2)
	t.Logf("Inland to inland (Region %d: %s -> Region %d: %s): %v", 
		inland1.ID, inland1.Name, inland2.ID, inland2.Name, result)
	
	// Should have Air, should not have Sea
	hasAir = false
	hasSea := false
	for _, connType := range result {
		if connType == enums.Air {
			hasAir = true
		}
		if connType == enums.Sea {
			hasSea = true
		}
	}
	if !hasAir {
		t.Error("Inland to inland connection should always have Air connection")
	}
	if hasSea {
		t.Error("Inland to inland connection should never have Sea connection")
	}
	
	// Test coastal to inland
	result = helpers.GetConnectionTypeBetweenTwoRegions(*coastal1, *inland1)
	t.Logf("Coastal to inland (Region %d: %s -> Region %d: %s): %v", 
		coastal1.ID, coastal1.Name, inland1.ID, inland1.Name, result)
	
	// Should have Air, should not have Sea
	hasAir = false
	hasSea = false
	for _, connType := range result {
		if connType == enums.Air {
			hasAir = true
		}
		if connType == enums.Sea {
			hasSea = true
		}
	}
	if !hasAir {
		t.Error("Coastal to inland connection should always have Air connection")
	}
	if hasSea {
		t.Error("Coastal to inland connection should never have Sea connection (inland region has no sea access)")
	}
} 