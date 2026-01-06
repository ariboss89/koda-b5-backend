package model

type User struct {
	Email    string
	Password string
}

type UserStore struct {
	User []User `json:"user"`
}
