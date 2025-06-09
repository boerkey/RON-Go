package constants

import (
	"ron/enums"
)

// Basic stability effects - simplified version
type StabilityEffects struct {
	ActionCostModifier float64 // How stability affects action costs
	TaxEfficiency     float64 // How stability affects tax collection
}

// Basic stability modifiers - simplified version
type StabilityModifiers struct {
	Buildings map[int]float64 // building type -> stability bonus
	Events    map[int]float64 // event types -> stability change
}

// What gives stability bonuses
var StabilityInfluences = StabilityModifiers{
	Buildings: map[int]float64{
		enums.BuildingManagement: 5, // +5 stability
		enums.BuildingMilitary:   3, // +3 stability
		enums.BuildingProduction: 2, // +2 stability
	},
	Events: map[int]float64{
		// Military events
		enums.EventVictory: 15,  // +15 stability
		enums.EventDefeat:  -15, // -15 stability
		
		// Economic events
		enums.EventEconomicBoom: 20,  // +20 stability
		enums.EventRecession:    -20, // -20 stability
		
		// Political events
		enums.EventElection:         10,  // +10 stability
		enums.EventCorruptionScandal: -20, // -20 stability
	},
}
