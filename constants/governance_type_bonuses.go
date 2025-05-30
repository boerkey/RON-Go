package constants

import (
	"ron/enums"
)


type GovernanceBonus struct {
	PopulationBonuses map[int]float64 // population type -> productivity bonus (e.g., 0.1 = +10%)
	ResourceBonuses   map[int]float64 // resource type -> production bonus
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
	},
	enums.GovernanceDemocracy: {
		PopulationBonuses: map[int]float64{
			enums.PopulationActivist:     0.10,
			enums.PopulationWorker:       0.05,
			enums.PopulationAdministrator: 0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceFood:     0.05,
			enums.ResourceMedicine: 0.05,
		},
	},
	enums.GovernanceCommunism: {
		PopulationBonuses: map[int]float64{
			enums.PopulationWorker:   0.15,
			enums.PopulationScientist: 0.05,
		},
		ResourceBonuses: map[int]float64{
			enums.ResourceCement:      0.10,
			enums.ResourceSteel:       0.10,
			enums.ResourceFood:        0.05,
			enums.ResourceKnowledge:  -0.05,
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
	},
}