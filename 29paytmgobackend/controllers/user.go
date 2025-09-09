package controllers

import (
	"database/sql"
	"encoding/json"
	"go-backend/config"
	"go-backend/models"
	"log"
	"net/http"
	"strings"
)

func SearchUserHandler(w http.ResponseWriter, r *http.Request) {
	// Parse the "filter" query param
	filter := r.URL.Query().Get("filter")
	searchQuery := "%" + strings.ToLower(filter) + "%"

	// Execute query
	rows, err := config.DB.Query(`
	SELECT id, username, firstName, lastName FROM User
	WHERE LOWER(username) LIKE ? OR LOWER(firstName) LIKE ? OR LOWER(lastName) LIKE ?`,
		searchQuery, searchQuery, searchQuery)

	if err != nil {
		http.Error(w, "Query error", http.StatusInternalServerError)
		return
	}

	// Parse rows
	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Username, &u.FirstName, &u.LastName); err != nil {
			http.Error(w, "Row scan error", http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	// Return JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"users": users})

}

func GetBalanceHandler(w http.ResponseWriter, r *http.Request) {
	// Extract userId from context (injected by AuthMiddleware)
	userIDRaw := r.Context().Value("userId")
	if userIDRaw == nil {
		http.Error(w, "User ID not found in context", http.StatusUnauthorized)
		return
	}

	userID, ok := userIDRaw.(int)
	if !ok {
		http.Error(w, "Invalid user ID type", http.StatusInternalServerError)
		return
	}

	// Query the database
	var balance int
	err := config.DB.QueryRow("SELECT balance FROM Account WHERE userId = ?", userID).Scan(&balance)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Account not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Respond with JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"userId":  userID,
		"balance": balance,
	})
}

type TransferRequest struct {
	Amount int `json:"amount"`
	To     int `json:"to"`
}

func TransferHandler(w http.ResponseWriter, r *http.Request) {
	userId := r.Context().Value("userId")
	if userId == "" {
		http.Error(w, `{"msg": "User ID header missing"}`, http.StatusBadRequest)
		return
	}

	var req TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"msg": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if req.Amount <= 0 {
		http.Error(w, `{"msg": "Invalid amount"}`, http.StatusBadRequest)
		return
	}

	tx, err := config.DB.Begin()
	if err != nil {
		http.Error(w, `{"msg": "Failed to start transaction"}`, http.StatusInternalServerError)
		return
	}

	var senderBalance int
	err = tx.QueryRow("SELECT balance FROM Account WHERE userId = ?", userId).Scan(&senderBalance)
	if err == sql.ErrNoRows {
		tx.Rollback()
		http.Error(w, `{"msg": "Sender not found"}`, http.StatusBadRequest)
		return
	} else if err != nil {
		tx.Rollback()
		http.Error(w, `{"msg": "Error querying sender"}`, http.StatusInternalServerError)
		return
	}

	if senderBalance < req.Amount {
		tx.Rollback()
		http.Error(w, `{"msg": "Insufficient Balance"}`, http.StatusBadRequest)
		return
	}

	var receiverExists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM Account WHERE userId = ?)", req.To).Scan(&receiverExists)
	if err != nil || !receiverExists {
		tx.Rollback()
		http.Error(w, `{"msg": "Receiver not found"}`, http.StatusBadRequest)
		return
	}

	_, err = tx.Exec("UPDATE Account SET balance = balance - ? WHERE userId = ?", req.Amount, userId)
	if err != nil {
		tx.Rollback()
		http.Error(w, `{"msg": "Failed to update sender"}`, http.StatusInternalServerError)
		return
	}

	_, err = tx.Exec("UPDATE Account SET balance = balance + ? WHERE userId = ?", req.Amount, req.To)
	if err != nil {
		tx.Rollback()
		http.Error(w, `{"msg": "Failed to update receiver"}`, http.StatusInternalServerError)
		return
	}

	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		http.Error(w, `{"msg": "Transaction commit failed"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"msg": "Amount transfer successful"})
}

// Struct for expected JSON body
type UpdateRequest struct {
	Username  string `json:"username"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userId := r.Context().Value("userId")
	if userId == "" {
		http.Error(w, `{"msg": "User ID header missing"}`, http.StatusBadRequest)
		return
	}

	// Parse and validate request body
	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"msg": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	// Build update query dynamically
	updateFields := []string{}
	values := []interface{}{}

	if req.Username != "" {
		updateFields = append(updateFields, "username = ?")
		values = append(values, req.Username)
	}
	if req.FirstName != "" {
		updateFields = append(updateFields, "firstName = ?")
		values = append(values, req.FirstName)
	}
	if req.LastName != "" {
		updateFields = append(updateFields, "lastName = ?")
		values = append(values, req.LastName)
	}

	if len(updateFields) == 0 {
		http.Error(w, `{"msg": "No fields to update"}`, http.StatusBadRequest)
		return
	}

	// Complete the query
	values = append(values, userId)
	query := "UPDATE User SET " + strings.Join(updateFields, ", ") + " WHERE id = ?"

	// Execute the update
	result, err := config.DB.Exec(query, values...)
	if err != nil {
		log.Println("Update failed:", err)
		http.Error(w, `{"msg": "Update failed"}`, http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, `{"msg": "User not found"}`, http.StatusNotFound)
		return
	}

	// Success response
	json.NewEncoder(w).Encode(map[string]string{
		"msg": "User information updated correctly",
	})
}
