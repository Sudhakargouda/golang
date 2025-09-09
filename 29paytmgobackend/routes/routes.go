package routes

import (
	"go-backend/controllers"
	"go-backend/middleware"

	"github.com/gorilla/mux"
)

func SetupRouter() *mux.Router {
	r := mux.NewRouter()

	// Public routes - no middleware
	r.HandleFunc("/signup", controllers.SignupHandler).Methods("POST")
	r.HandleFunc("/signin", controllers.SigninHandler).Methods("POST")

	// Protected routes - require JWT authentication
	protected := r.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware)

	// Example protected route
	protected.HandleFunc("/user/bulk", controllers.SearchUserHandler).Methods("GET")
	protected.HandleFunc("/user/balance", controllers.GetBalanceHandler).Methods("GET")
	protected.HandleFunc("/user/update", controllers.UpdateUserHandler).Methods("PUT")
	protected.HandleFunc("/user/transfer", controllers.TransferHandler).Methods("POST")

	return r
}
