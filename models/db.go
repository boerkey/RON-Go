package models

import "time"

// ZENT IS A NAME OF MONEY

type Resource struct {
	ID        int       `json:"id"`
	Amount uint16    `json:"amount"`
}

type Technology struct {
	ID    int       `json:"id"`
	Level uint16    `json:"level"`
}

type PopulationData struct {
	ID        int       `json:"id"`
	CompletionTime uint16    `json:"completion_time"` // as minutes
	RequiredResources []Resource  `json:"required_resources"`
	RequiredTechnologies []Technology  `json:"required_technologies"`
	RequiredZent uint16 `json:"required_zent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TechnologyData struct {
	ID        int       `json:"id"`
	CompletionTime uint16    `json:"completion_time"` // as minutes
	RequiredResources []Resource  `json:"required_resources"`
	RequiredTechnologies []Technology  `json:"required_technologies"`
	RequiredZent uint16 `json:"required_zent"`
}

type BuildingData struct {
	ID        int       `json:"id"`
	CompletionTime uint16    `json:"completion_time"` // as minutes
	RequiredResources []Resource  `json:"required_resources"`
	RequiredTechnologies []Technology  `json:"required_technologies"`
	RequiredZent uint16 `json:"required_zent"`
}

type RequiredResourceData struct {
	ID        int       `json:"id"`
	ResourceID int `json:"resource_id"`
	Amount uint32 `json:"amount"`
}

type UnitData struct {
	ID        int       `json:"id"`
	Attack    uint8 `json:"attack"` // Raw
	Health    uint16 `json:"health"` // Raw
	Defence   uint8 `json:"defence"` // Applies as ratio - Ex 1 means = 5%
	Type  	  uint8 `json:"type"` // Land, Sea, Air
	Category uint8 `json:"category"` // Infantry, Cavalry, Artillery, Air, Naval.. etc
	Mobility  uint8 `json:"mobility"` // Both for movement speed and initiative
	ShootPerRound uint8 `json:"shoot_per_round"` // How many times unit can shoot per round * Attack
	ShootRange uint8 `json:"shoot_range"` // How many squares unit can shoot
	DamageMultiplierToLand float64 `gorm:"type:decimal(5,2);default:0" json:"damage_multiplier_to_land"` // How much damage unit does to land units
	DamageMultiplierToSea float64 `gorm:"type:decimal(5,2);default:0" json:"damage_multiplier_to_sea"` // How much damage unit does to sea units
	DamageMultiplierToAir float64 `gorm:"type:decimal(5,2);default:0" json:"damage_multiplier_to_air"` // How much damage unit does to air units

	RequiredAmmunitionType uint8 `json:"required_ammunition_type"` // Ammo type required for unit to shoot
	RequiredPopulation []uint8 `json:"required_population"` // Population required for unit to train - Soldier, Technician etc..
	RequiredResources []RequiredResourceData `json:"required_resources"`
	RequiredZent uint32 `json:"required_zent"`
}

type Country struct {
	ID   int       `json:"id"`
	Name string `json:"name"`
	HistoricalName string `json:"historical_name"`
	Left float64 `json:"left"` // as in Figma
	Top float64 `json:"top"` // as in Figma
	Size uint16 `json:"size"` // in square km
	Width float64 `json:"width"` // as in Figma
	Height float64 `json:"height"` // as in Figma
	Regions []uint16 `json:"regions"`
}

type Region struct {
	ID        int       `json:"id"`
	Name string `json:"name"`
	HistoricalName string `json:"historical_name"`
	Left float64 `json:"left"` // as in Figma
	Top float64 `json:"top"` // as in Figma
	Size uint16 `json:"size"` // in square km
	CountryID int `json:"country_id"`
	Width float64 `json:"width"` // as in Figma
	Height float64 `json:"height"` // as in Figma
	NeighboringRegions []uint16 `json:"neighboring_regions"`
	AverageTemperature float64 `json:"average_temperature"`
	HasSeaConnection bool `json:"has_sea_connection"`
	ResourceIDs []int `json:"resource_ids"`
}