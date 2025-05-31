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
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type BuildingData struct {
	ID        int       `json:"id"`
	CompletionTime uint16    `json:"completion_time"` // as minutes
	RequiredResources []Resource  `json:"required_resources"`
	RequiredTechnologies []Technology  `json:"required_technologies"`
	RequiredZent uint16 `json:"required_zent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}