package models

import "time"

type User struct {
	ID             int       `json:"id" db:"id"`
	Username       string    `json:"username" db:"username"`
	FirstName      string    `json:"firstname" db:"firstname"`
	LastName       string    `json:"lastname" db:"lastname"`
	Phonenumber    string    `json:"phonenumber" db:"phonenumber"`
	Password       string    `json:"-" db:"password"` /// مخفی در خروجی
	CreateDateTime time.Time `json:"createdatetime" db:"createdatetime"`
}

type Role struct {
	ID          int    `json:"id" db:"id"`
	Title       string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
}

type UserRole struct {
	UserId int `json:"userId" db:"userId"`
	RoleId int `json:"roleId" db:"roleId"`
}

type RegisterRequest struct {
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required,min=6"`
	FirstName   string `json:"firstname" binding:"required"`
	LastName    string `json:"lastname" binding:"required"`
	PhoneNumber string `json:"PhoneNumber" binding:"required"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
