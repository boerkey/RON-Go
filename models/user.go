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
	ReqExp    uint64    `json:"req_exp"`
	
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

