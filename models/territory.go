package models

import "time"

type Territory struct {
	ID        uint64       `json:"id"`
	CountryID uint8       `json:"country_id"` // top level
	RegionID    uint16    `json:"region_id"` // inner level

	// Core metrics affecting bloc behavior and success
	Stability  int8    `json:"stability"`  // 0-100: Affects revolt risk, economic efficiency, and diplomatic relations
	Happiness  int8    `json:"happiness"`  // 0-100: Population satisfaction, affects productivity and recruitment
	Loyalty    int8    `json:"loyalty"`    // 0-100: Likelihood of remaining in current alliance/empire
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Populations TerritoryPopulations `gorm:"foreignKey:TerritoryID;constraint:OnDelete:CASCADE;" json:"populations"`
	Buildings []TerritoryBuilding `gorm:"foreignKey:TerritoryID;constraint:OnDelete:CASCADE;" json:"buildings"`
	Resources []TerritoryResource `gorm:"foreignKey:TerritoryID;constraint:OnDelete:CASCADE;" json:"resources"`
}

type TerritoryPopulations struct {
	ID        uint64       `json:"id"`
	TerritoryID uint16       `json:"territory_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TerritoryBuilding struct {
	ID        uint64       `json:"id"`
	TerritoryID uint64       `json:"territory_id"`
	BuildingID uint16 `json:"building_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TerritoryResource struct {
	ID        uint64       `json:"id"`
	TerritoryID uint64       `json:"territory_id"`
	ResourceID uint16 `json:"resource_id"`
	YieldMultiplier float64 `gorm:"type:decimal(5,2);default:0" json:"yield_multiplier"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
