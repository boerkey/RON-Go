package constants

import (
	"ron/enums"
)


type GovernanceBonus struct {
	PopulationBonuses map[int]float64 // population type -> productivity bonus (e.g., 0.1 = +10%)
	ResourceBonuses   map[int]float64 // resource type -> production bonus
	LandBonuses       map[string]float64 // land properties -> social bonus (happiness, freedom, loyalty, prosperity, unrest)
}

var GovernanceTypeBonuses = map[int]GovernanceBonus{
	enums.GovernanceAuthoritarian: {
		PopulationBonuses: map[int]float64{
			enums.PopulationSoldier:       0.10,
			enums.PopulationAdministrator: 0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceSteel: 0.10,
		},
		LandBonuses: map[string]float64{
			"happiness":  -0.05, // Oppressive control reduces life satisfaction
			"freedom":    -0.20, // Centralized power severely limits freedoms
			"loyalty":    0.10,  // Strong state apparatus enforces loyalty
			"prosperity": 0.05,  // Efficient centralized decision-making
			"unrest":     -0.10, // Strong control suppresses dissent
		},
	},
	enums.GovernanceTechnocracy: {
		PopulationBonuses: map[int]float64{
			enums.PopulationTechnician:    0.15,
			enums.PopulationScientist:     0.15,
			enums.PopulationAdministrator: 0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceElectronics: 0.15,
			enums.ResourceKnowledge:   0.10,
		},
		LandBonuses: map[string]float64{
			"happiness":  0.00,  // Efficient but potentially elitist - neutral
			"freedom":    -0.05, // Expert rule may limit popular participation
			"loyalty":    0.05,  // Competent governance builds some loyalty
			"prosperity": 0.15,  // Expert management significantly boosts economic efficiency
			"unrest":     0.05,  // Non-experts may feel excluded from power
		},
	},
	enums.GovernanceTheocracy: {
		PopulationBonuses: map[int]float64{
			enums.PopulationReligious: 0.15,
			enums.PopulationSoldier:   0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceMedicine:  0.05,
			enums.ResourceKnowledge: -0.10,
		},
		LandBonuses: map[string]float64{
			"happiness":  0.05,  // Religious alignment provides comfort to believers
			"freedom":    -0.15, // Religious law restricts personal freedoms
			"loyalty":    0.15,  // Divine authority commands strong loyalty
			"prosperity": -0.05, // Religious focus may limit economic priorities
			"unrest":     0.10,  // Non-believers and secular elements create tension
		},
	},
	enums.GovernanceMilitarism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationSoldier: 0.20,
			enums.PopulationWorker:  0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceSteel: 0.15,
			enums.ResourceOil:   0.10,
		},
		LandBonuses: map[string]float64{
			"happiness":  -0.05, // Military discipline and focus limits civilian comfort
			"freedom":    -0.10, // Military hierarchy restricts freedoms
			"loyalty":    0.15,  // Military culture emphasizes loyalty and duty
			"prosperity": 0.00,  // Military spending balanced by industrial needs
			"unrest":     -0.05, // Military order maintains discipline
		},
	},
	enums.GovernanceDemocracy: {
		PopulationBonuses: map[int]float64{
			enums.PopulationActivist:      0.10,
			enums.PopulationWorker:        0.05,
			enums.PopulationAdministrator: 0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceFood:     0.05,
			enums.ResourceMedicine: 0.05,
		},
		LandBonuses: map[string]float64{
			"happiness":  0.10,  // Popular participation and representation increase satisfaction
			"freedom":    0.20,  // Democratic governance maximizes personal freedoms
			"loyalty":    0.00,  // Neutral - loyalty to system varies with satisfaction
			"prosperity": 0.05,  // Democratic institutions support economic growth
			"unrest":     -0.15, // Democratic outlets for grievances significantly reduce unrest
		},
	},
	enums.GovernanceCommunism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationWorker:    0.15,
			enums.PopulationScientist: 0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceCement:     0.10,
			enums.ResourceSteel:      0.10,
			enums.ResourceFood:       0.05,
			enums.ResourceKnowledge: -0.05,
		},
		LandBonuses: map[string]float64{
			"happiness":  0.05,  // Collective ownership provides some satisfaction
			"freedom":    -0.15, // Collective control limits individual choices
			"loyalty":    0.10,  // Ideological commitment to collective system
			"prosperity": -0.05, // Central planning can be less efficient
			"unrest":     0.00,  // Neutral - depends on implementation success
		},
	},
	enums.GovernanceMonarchy: {
		PopulationBonuses: map[int]float64{
			enums.PopulationAdministrator: 0.10,
			enums.PopulationReligious:     0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceMedicine: 0.05,
		},
		LandBonuses: map[string]float64{
			"happiness":  0.00,  // Neutral - depends on ruler quality
			"freedom":    -0.10, // Royal authority limits freedoms
			"loyalty":    0.10,  // Traditional loyalty to crown and hierarchy
			"prosperity": 0.00,  // Neutral - varies greatly with ruler competence
			"unrest":     -0.05, // Traditional authority provides some stability
		},
	},
}