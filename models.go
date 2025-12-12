// models/models.go
package models

import "time"

type Material struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Author     string    `json:"author"`
	Topic      string    `json:"topic"`
	Difficulty string    `json:"difficulty"`
	AddedDate  time.Time `json:"added_date"`
}

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}