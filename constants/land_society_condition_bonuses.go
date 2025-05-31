package constants

import (
	"ron/enums"
)

// SocietyConditionEffects defines how each society condition affects land management
type SocietyConditionEffects struct {
	// Core mechanical effects (what the condition does to the game)
	ProductionBonus     float64 // Happiness -> How much bonus/penalty to population production
	TaxGeneration      float64 // Prosperity -> Multiplier for tax income from this land
	OperationSuccess   float64 // Loyalty -> Success rate modifier for all operations (building, recruitment, etc.)
	PopulationGrowth   float64 // Peace -> Population growth/decline rate modifier
	ResearchSpeed      float64 // Freedom -> Research and innovation speed modifier
}

// SocietyConditionModifiers defines what affects each society condition
type SocietyConditionModifiers struct {
	Buildings map[int]float64    // building type -> condition modifier
	Resources map[int]float64    // resource type -> condition modifier (abundance/scarcity)
	Events    map[string]float64 // event types -> condition modifier
}

// How society conditions translate to mechanical effects
// Values are per percentage point (e.g., 0.01 = 1% condition gives 1% effect)
var SocietyConditionMechanics = map[string]SocietyConditionEffects{
	"happiness": {
		ProductionBonus: 0.02, // Each 1% happiness = +2% production bonus (max 200% at 100 happiness)
	},
	"prosperity": {
		TaxGeneration: 0.015, // Each 1% prosperity = +1.5% tax income (max 150% at 100 prosperity)
	},
	"loyalty": {
		OperationSuccess: 0.01, // Each 1% loyalty = +1% operation success rate (max 100% success bonus)
	},
	"peace": {
		PopulationGrowth: 0.02, // Each 1% peace = +2% population growth rate (max 200% at 100 peace)
	},
	"freedom": {
		ResearchSpeed: 0.015, // Each 1% freedom = +1.5% research speed (max 150% at 100 freedom)
	},
}

// What affects each society condition
// Note: Building-specific effects will be implemented when more building types are defined
var SocietyConditionInfluences = map[string]SocietyConditionModifiers{
	"happiness": {
		Buildings: map[int]float64{
			// Basic building effects using current enums
			enums.BuildingProduction: 3,   // +3 happiness (employment and purpose)
			enums.BuildingManagement: 2,   // +2 happiness (organization and services)
			enums.BuildingMilitary:   -2,  // -2 happiness (militaristic presence)
			enums.BuildingDefence:    1,   // +1 happiness (security and protection)
		},
		Resources: map[int]float64{
			enums.ResourceFood:      15,  // +15 happiness when abundant food
			enums.ResourceMedicine:  10,  // +10 happiness when good healthcare
			enums.ResourceOil:       -5,  // -5 happiness (pollution and industrialization)
		},
		Events: map[string]float64{
			"festival":        20,  // +20 happiness during festivals
			"famine":         -30,  // -30 happiness during food shortage
			"victory":         15,  // +15 happiness after military victory
			"defeat":         -20,  // -20 happiness after military defeat
			"high_taxes":     -10,  // -10 happiness from excessive taxation
		},
	},
	"prosperity": {
		Buildings: map[int]float64{
			enums.BuildingProduction: 15,  // +15 prosperity (economic production)
			enums.BuildingStorage:    8,   // +8 prosperity (resource security)
			enums.BuildingManagement: 10,  // +10 prosperity (efficient administration)
			enums.BuildingMilitary:   -3,  // -3 prosperity (resources diverted to military)
		},
		Resources: map[int]float64{
			enums.ResourceSteel:       10,  // +10 prosperity (industrial capacity)
			enums.ResourceOil:         12,  // +12 prosperity (energy for industry)
			enums.ResourceElectronics: 15,  // +15 prosperity (high-tech industry)
			enums.ResourceKnowledge:   8,   // +8 prosperity (innovation)
		},
		Events: map[string]float64{
			"trade_agreement": 25,  // +25 prosperity from new trade deals
			"economic_boom":   30,  // +30 prosperity during good times
			"recession":      -25,  // -25 prosperity during economic downturn
			"war":           -15,  // -15 prosperity during wartime disruption
		},
	},
	"loyalty": {
		Buildings: map[int]float64{
			enums.BuildingMilitary:   15,  // +15 loyalty (strength and protection)
			enums.BuildingManagement: 8,   // +8 loyalty (government services)
			enums.BuildingDefence:    10,  // +10 loyalty (security and protection)
			enums.BuildingProduction: 3,   // +3 loyalty (employment and stability)
		},
		Resources: map[int]float64{
			enums.ResourceFood:      5,   // +5 loyalty (government provides)
			enums.ResourceMedicine:  3,   // +3 loyalty (government cares)
		},
		Events: map[string]float64{
			"victory":           25,  // +25 loyalty after military success
			"liberation":        30,  // +30 loyalty after being liberated
			"defeat":           -20,  // -20 loyalty after military defeat
			"corruption_scandal": -25, // -25 loyalty from government corruption
			"foreign_influence": -15,  // -15 loyalty from external propaganda
		},
	},
	"peace": {
		Buildings: map[int]float64{
			enums.BuildingMilitary: 15,  // +15 peace (defense capability)
			enums.BuildingDefence:  20,  // +20 peace (strong defenses)
			enums.BuildingManagement: 5, // +5 peace (social services)
		},
		Resources: map[int]float64{
			enums.ResourceFood:      8,   // +8 peace (no hunger-driven unrest)
			enums.ResourceMedicine:  5,   // +5 peace (health reduces desperation)
		},
		Events: map[string]float64{
			"border_conflict":    -25, // -25 peace during border tensions
			"terrorist_attack":   -30, // -30 peace after attacks
			"peace_treaty":       40,  // +40 peace after signing peace agreement
			"ceasefire":          20,  // +20 peace during ceasefire
			"refugee_crisis":     -15, // -15 peace from population displacement
		},
	},
	"freedom": {
		Buildings: map[int]float64{
			enums.BuildingManagement: 5,   // +5 freedom (administrative services)
			enums.BuildingProduction: 3,   // +3 freedom (economic opportunity)
			enums.BuildingMilitary:   -10, // -10 freedom (military control)
			enums.BuildingDefence:    -5,  // -5 freedom (security restrictions)
		},
		Resources: map[int]float64{
			enums.ResourceKnowledge:   10,  // +10 freedom (education enables liberty)
			enums.ResourceElectronics: 5,   // +5 freedom (communication technology)
		},
		Events: map[string]float64{
			"democratic_reform":  30,  // +30 freedom from political liberalization
			"constitution":       25,  // +25 freedom from rights protection
			"martial_law":       -35,  // -35 freedom during emergency powers
			"censorship":        -20,  // -20 freedom from information control
			"election":           15,  // +15 freedom from democratic participation
		},
	},
}

