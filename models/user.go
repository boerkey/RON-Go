package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Name  	  string    `json:"name"`
	ImgUrl    string    `json:"img_url"`
	GroupID   int       `json:"group_id"`
	Zent     uint64    `json:"zent"`
	Level     uint16    `json:"level"`
	Exp       uint64    `json:"exp"`
	RequiredExp    uint64    `json:"required_exp"`
	
	// Military prowess and warfare capabilities
	MilitaryCommand int8 `json:"military_command"` // Affects:
	// - Army leadership and organization
	// - Combat tactics and strategy
	// - Military technology advancement
	// - Fortress and defense planning
	// - Troop morale and discipline
	
	// Economic and administrative efficiency
	Administration int8 `json:"administration"` // Affects:
	// - Resource and treasury management
	// - Infrastructure development
	// - Population and territory management
	// - Tax collection and efficiency
	// - Project and construction management
	
	// International relations and negotiations
	Communication int8 `json:"communication"` // Affects:
	// - Foreign relations and alliances
	// - Trade agreements and negotiations
	// - Cultural influence and soft power
	// - Peace treaty effectiveness
	// - International reputation
	
	// Covert operations and information warfare
	Intrigue int8 `json:"intrigue"` // Affects:
	// - Espionage and counter-intelligence
	// - Secret operations and plots
	// - Information gathering and analysis
	// - Political manipulation
	// - Internal security

	Production int8 `json:"production"` // Affects:
	// - Resource production and efficiency
	// - Infrastructure development
	// - Population and territory management
	// - Tax collection and efficiency
	// - Project and construction management
	
	
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Auth UserAuth `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"auth"`
}

type UserAuth struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Email     string    `json:"email"`
	IsRegistered bool    `json:"is_registered"`
	EmailVerified bool    `json:"email_verified"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

