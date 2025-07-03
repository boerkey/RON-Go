package models

import "time"

type Bloc struct {
	ID        int       `json:"id"`
	LeaderID  int       `json:"leader_id"`
	ImgUrl    string    `json:"img_url"`
	Type      uint8       `json:"type"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Lands 	[]BlocTerritory   `gorm:"foreignKey:BlocID;constraint:OnDelete:CASCADE;" json:"lands"`
	Members []BlocMember `gorm:"foreignKey:BlocID;constraint:OnDelete:CASCADE;" json:"members"`
}

type BlocMember struct {
	ID        int       `json:"id"`
	Role      uint8       `json:"role"` // 1: leader, 2: member
	BlocID   int       `json:"bloc_id"`
	UserID    int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BlocTerritory is a territory that belongs to a bloc
// Every gained or lost land(within the same RegionID and CountryID) should modify same BlocTerritory.
type BlocTerritory struct {
	ID        int       `json:"id"`
	BlocID   int       `json:"bloc_id"`
	CountryID uint8       `json:"country_id"` // top level
	RegionID    uint16    `json:"region_id"` // inner level
	Size        uint16    `json:"size"` // Every 10km2 = 1 size

	// Core metrics affecting bloc behavior and success
	Stability  int8    `json:"stability"`  // 0-100: Affects revolt risk, economic efficiency, and diplomatic relations
	Happiness  int8    `json:"happiness"`  // 0-100: Population satisfaction, affects productivity and recruitment
	Loyalty    int8    `json:"loyalty"`    // 0-100: Likelihood of remaining in current alliance/empire
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Population BlocLandPopulation `gorm:"foreignKey:BlocLandID;constraint:OnDelete:CASCADE;" json:"population"`
}

type BlocLandPopulation struct {
	ID        int       `json:"id"`
	BlocLandID int       `json:"bloc_land_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}