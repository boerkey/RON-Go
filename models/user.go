package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Name  	  string    `json:"name"`
	ImgUrl    string    `json:"img_url"`
	GroupID   int       `json:"group_id"`
	Money     uint64    `json:"money"`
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
	Diplomacy int8 `json:"diplomacy"` // Affects:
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
	
	// Scientific and technological advancement
	Scholarship int8 `json:"scholarship"` // Affects:
	// - Research and development speed
	// - Technology advancement
	// - Education system quality
	// - Innovation rate
	// - Scientific breakthroughs
	
	// Personal influence and crisis management
	Leadership int8 `json:"leadership"` // Affects:
	// - Population loyalty and happiness
	// - Crisis management effectiveness
	// - Advisor recruitment and efficiency
	// - Decision making quality
	// - National unity and morale
	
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

