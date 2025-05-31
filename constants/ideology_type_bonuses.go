package constants

import (
	"ron/enums"
)

type IdeologyBonus struct {
	PopulationBonuses map[int]float64    // population type -> productivity bonus (e.g., 0.1 = +10%)
	ResourceBonuses   map[int]float64    // resource type -> production bonus
	LandBonuses       map[string]float64 // land properties -> social bonus (happiness, freedom, loyalty, prosperity, unrest)
}

// IdeologyTypeBonuses defines how different ideologies affect GroupLand properties
// Positive values increase the property, negative values decrease it
// Values are multipliers (0.1 = +10%, -0.05 = -5%)
var IdeologyTypeBonuses = map[int]IdeologyBonus{
	enums.IdeologyLiberalism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationActivist:      0.15, // Liberal ideology empowers civil rights activism
			enums.PopulationScientist:     0.10, // Freedom of inquiry and research
			enums.PopulationAdministrator: 0.05, // Democratic institutions need good administration
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceKnowledge:   0.15, // Free exchange of ideas and education
			enums.ResourceElectronics: 0.10, // Innovation and technological freedom
			enums.ResourceMedicine:    0.05, // Investment in public health and welfare
		},
		LandBonuses: map[string]float64{
			"happiness":  0.10,  // Democratic freedoms and rights increase contentment
			"freedom":    0.20,  // Core principle of liberalism - highest freedom boost
			"loyalty":    -0.05, // Individualism may reduce collective loyalty
			"prosperity": 0.05,  // Free markets and innovation promote economic growth
			"peace":     0.10, // Democratic outlets for grievances reduce unrest
		},
	},
	enums.IdeologyConservatism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationReligious:     0.10, // Traditional values align with religious populations
			enums.PopulationAdministrator: 0.10, // Respect for established institutions and hierarchy
			enums.PopulationWorker:        0.05, // Traditional work ethic and stability
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceFood:     0.05, // Focus on traditional agriculture and family values
			enums.ResourceMedicine: 0.05, // Conservative healthcare and traditional remedies
		},
		LandBonuses: map[string]float64{
			"happiness":  0.05,  // Stability and tradition provide comfort
			"freedom":    -0.05, // Traditional values may restrict some personal freedoms
			"loyalty":    0.15,  // Strong emphasis on loyalty to established order
			"prosperity": 0.00,  // Neutral - stable but not necessarily growth-focused
			"peace":     0.15, // Emphasis on social stability and order
		},
	},
	enums.IdeologySocialism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationWorker:   0.15, // Worker solidarity and collective labor rights
			enums.PopulationActivist: 0.10, // Social justice activism and collective action
			enums.PopulationScientist: 0.05, // Social research and planned development
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceFood:     0.10, // Focus on feeding everyone and agricultural collectives
			enums.ResourceMedicine: 0.10, // Universal healthcare and social medicine
			enums.ResourceCement:   0.05, // Public infrastructure and social housing
		},
		LandBonuses: map[string]float64{
			"happiness":  0.10,  // Welfare policies and equality improve quality of life
			"freedom":    -0.05, // Collective decisions may limit individual choice
			"loyalty":    0.10,  // Social solidarity and collective identity
			"prosperity": 0.05,  // Welfare policies improve living standards
			"peace":     -0.05, // Addressing inequality reduces social tension
		},
	},
	enums.IdeologyCommunism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationWorker:    0.20, // Workers are the vanguard of communist society
			enums.PopulationScientist: 0.05, // State-directed scientific research
			enums.PopulationSoldier:   0.05, // Revolutionary army and people's defense
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceSteel:       0.15, // Heavy industry and industrial revolution
			enums.ResourceCement:      0.15, // Massive infrastructure and housing projects
			enums.ResourceFood:        0.10, // Collective agriculture and state farms
			enums.ResourceKnowledge:  -0.10, // Central control may limit free inquiry
		},
		LandBonuses: map[string]float64{
			"happiness":  0.05,  // Equality provides some satisfaction but system is restrictive
			"freedom":    -0.15, // State control heavily limits individual freedoms
			"loyalty":    0.15,  // Strong ideological commitment to the system
			"prosperity": -0.05, // Planned economies can be less efficient
			"peace":     -0.05,  // Authoritarian control can create underground resistance
		},
	},
	enums.IdeologyFascism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationSoldier:       0.25, // Militarism and glorification of the military
			enums.PopulationAdministrator: 0.10, // Strong state apparatus and bureaucracy
			enums.PopulationWorker:        0.05, // Mobilization of labor for state goals
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceSteel: 0.20, // Military-industrial complex and war preparation
			enums.ResourceOil:   0.15, // Fuel for war machine and mechanized forces
			enums.ResourceFood: -0.05, // Resources diverted to military production
		},
		LandBonuses: map[string]float64{
			"happiness":  -0.10, // Oppressive system reduces overall life satisfaction
			"freedom":    -0.25, // Totalitarian control severely restricts all freedoms
			"loyalty":    0.20,  // Intense nationalism and propaganda build strong state loyalty
			"prosperity": 0.05,  // Militarism and state direction can boost certain sectors
			"peace":     -0.15,  // Oppression and suppression breed significant resistance
		},
	},
	enums.IdeologyKemalism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationAdministrator: 0.10, // Modern state-building and efficient administration
			enums.PopulationScientist:     0.10, // Emphasis on education and scientific progress
			enums.PopulationTechnician:    0.10, // Technological modernization and industrialization
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceKnowledge:   0.15, // Strong focus on education and modernization
			enums.ResourceElectronics: 0.10, // Technological advancement and industry
			enums.ResourceSteel:       0.05, // Infrastructure development and industrialization
		},
		LandBonuses: map[string]float64{
			"happiness":  0.05,  // Modernization and progressive reforms improve life
			"freedom":    -0.05, // State-led approach may limit some individual freedoms
			"loyalty":    0.10,  // Nationalism combined with progressive ideals
			"prosperity": 0.10,  // Strong focus on development and modernization
			"peace":     0.05, // Reforms help address social grievances
		},
	},
}