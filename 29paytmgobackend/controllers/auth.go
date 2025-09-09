package controllers

import (
	"encoding/json"
	"go-backend/config"
	"go-backend/utils"
	"math/rand"
	"net/http"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

var validate = validator.New()

type SignupInput struct {
	Username  string `json:"username" validate:"required,min=3"`
	Password  string `json:"password" validate:"required,min=6"`
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
}

func SignupHandler(w http.ResponseWriter, r *http.Request) {
	var input SignupInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid json input", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(input); err != nil {
		http.Error(w, "Invalid struct type", http.StatusBadRequest)
		return
	}

	var exists int
	err := config.DB.QueryRow("Select Count(*) from User where username = ?", input.Username).Scan(&exists)
	if err != nil {
		http.Error(w, "Database Error", http.StatusInternalServerError)
		return
	}

	if exists > 0 {
		http.Error(w, "User already exist", http.StatusInternalServerError)
		return
	}

	//hasing password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	if err != nil {
		http.Error(w, "Password hashing error", http.StatusInternalServerError)
		return
	}

	result, err := config.DB.Exec("INSERT INTO User (username, password, firstName, lastName) VALUES (?,?,?,?)", input.Username, string(hashedPassword), input.FirstName, input.LastName)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	userID, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Failed to get user ID", http.StatusInternalServerError)
		return
	}

	balance := 1 + rand.Intn(1000)
	_, err = config.DB.Exec("INSERT INTO Account (userId, balance) VALUES (?,?)", userID, balance)
	if err != nil {
		http.Error(w, "Failed to create account", http.StatusInternalServerError)
		return
	}

	token, err := utils.GenerateJWT(int(userID))
	if err != nil {
		http.Error(w, "Failed to Generate token", http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"token": token,
		"msg":   "signup successful",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type SignInInput struct {
	Username string `json:"username" validate:"required,min=3"`
	Password string `json:"password" validate:"required,min=6"`
}

func SigninHandler(w http.ResponseWriter, r *http.Request) {
	var input SignInInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid json input", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(input); err != nil {
		http.Error(w, "Invalid struct type", http.StatusBadRequest)
		return
	}

	var hashedPassword string
	var userID int

	err := config.DB.QueryRow("SELECT id, password FROM User WHERE username = ?", input.Username).Scan(&userID, &hashedPassword)
	if err != nil {
		http.Error(w, "Comparing went wrong", http.StatusInternalServerError)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(input.Password))
	if err != nil {
		http.Error(w, "password Incorrect", http.StatusInternalServerError)
		return
	}

	token, err := utils.GenerateJWT(userID)
	if err != nil {
		http.Error(w, "jwt token error", http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"token": token,
		"msg":   "Signin successful",
	}

	w.Header().Set("Content-Type", "Application/json")
	json.NewEncoder(w).Encode(response)
}
