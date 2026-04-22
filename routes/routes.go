package routes

import (
	"net/http"

	"Go-REST-API-app/handlers"
	"Go-REST-API-app/middleware"
	"Go-REST-API-app/repository"

	"go.mongodb.org/mongo-driver/mongo"
)

// Setup registers all routes and returns the root handler
func Setup(db *mongo.Database) http.Handler {
	repo := repository.NewProductRepository(db)
	ph := handlers.NewProductHandler(repo)

	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("GET /api/v1/health", handlers.HealthCheck)

	// Products
	mux.HandleFunc("GET /api/v1/products", ph.GetProducts)
	mux.HandleFunc("GET /api/v1/products/{id}", ph.GetProduct)
	mux.HandleFunc("POST /api/v1/products", ph.CreateProduct)
	mux.HandleFunc("PUT /api/v1/products/{id}", ph.UpdateProduct)
	mux.HandleFunc("DELETE /api/v1/products/{id}", ph.DeleteProduct)

	return middleware.Chain(mux,
		middleware.Logger,
		middleware.CORS,
		middleware.JSONContentType,
	)
}
