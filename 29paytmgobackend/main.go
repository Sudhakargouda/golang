// package main

// import (
// 	"fmt"
// 	"go-backend/config"
// 	"go-backend/routes"
// 	"log"
// 	"net/http"
// )

// func main() {
// 	fmt.Println("Welcome to golang paytm")
// 	config.Connect() // connect to DB

// 	r := routes.SetupRouter()

// 	log.Println("Server running on :8080")
// 	http.ListenAndServe(":8080", r)
// }

package main

import (
	"fmt"
	"go-backend/config"
	"go-backend/routes"
	"log"
	"net/http"

	"github.com/rs/cors"
)

func main() {
	fmt.Println("Welcome to golang paytm")
	config.Connect() // connect to DB

	r := routes.SetupRouter()

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}).Handler(r)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", corsHandler))
}
