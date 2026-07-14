package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/AdarshJha-1/Taskify/backend/internal/routes"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()

	credentials := handlers.AllowCredentials()
	methods := handlers.AllowedMethods([]string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete})
	origins := handlers.AllowedOrigins([]string{os.Getenv("ORIGINS")})
	headers := handlers.AllowedHeaders([]string{"Content-Type", "Authorization"})

	routes.Health(router)
	routes.TodoRoutes(router)
	routes.UserRoutes(router)

	fmt.Println("Server is running...")
	log.Fatal(http.ListenAndServe(":3000", handlers.CORS(credentials, methods, origins, headers)(router)))
}
