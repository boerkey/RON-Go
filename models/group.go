package models

import "time"

type Group struct {
	ID        int       `json:"id"`
	LeaderID  int       `json:"leader_id"`
	ImgUrl    string    `json:"img_url"`
	Type      uint8       `json:"type"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Lands 	[]GroupLand   `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE;" json:"lands"`
	Members []GroupMember `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE;" json:"members"`
}

type GroupMember struct {
	ID        int       `json:"id"`
	GroupID   int       `json:"group_id"`
	UserID    int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GroupLand struct {
	ID        int       `json:"id"`
	GroupID   int       `json:"group_id"`
	LandID    uint16    `json:"land_id"` // smallest block that it belongs to. sub country land or country land

	Happiness uint8    `json:"happiness"` // as a rate %
	Freedom   uint8    `json:"freedom"` // as a rate %
	Loyalty   uint8    `json:"loyalty"` // as a rate %
	Prosperity uint8    `json:"prosperity"` // as a rate %
	Unrest     uint8    `json:"unrest"` // as a rate %
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Population GroupLandPopulation `gorm:"foreignKey:GroupLandID;constraint:OnDelete:CASCADE;" json:"population"`
}

type GroupLandPopulation struct {
	ID        int       `json:"id"`
	GroupLandID int       `json:"group_land_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}