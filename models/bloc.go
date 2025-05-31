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

type BlocTerritory struct {
	ID        int       `json:"id"`
	BlocID   int       `json:"bloc_id"`
	CountryID uint8       `json:"country_id"` // top level
	RegionID    uint16    `json:"region_id"` // inner level

	Happiness int8    `json:"happiness"` // as a rate %
	Freedom   int8    `json:"freedom"` // as a rate %
	Loyalty   int8    `json:"loyalty"` // as a rate %
	Prosperity int8    `json:"prosperity"` // as a rate %
	Peace     int8    `json:"peace"` // as a rate %
	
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