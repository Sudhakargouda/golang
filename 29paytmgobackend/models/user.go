package models

type User struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type Account struct {
	ID      int `json:"id"`
	UserID  int `json:"userId"`
	Balance int `json:"balance"`
}
