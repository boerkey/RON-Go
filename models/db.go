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