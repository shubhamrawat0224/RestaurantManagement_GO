Restaurant Management API
A RESTful API for managing restaurant operations, built with Go, Gin, and MongoDB.

Features
User authentication (signup, login)
CRUD for menus, foods, tables, orders, order items, invoices
JWT-based authentication middleware
MongoDB for persistent storage
Modular code structure

Project Structure
controllers/      # Business logic for each resource
database/         # MongoDB connection helpers
helpers/          # Utility functions (e.g., JWT token helpers)
middleware/       # Authentication middleware
models/           # Data models for MongoDB
routes/           # API route definitions
main.go           # Application entry point
go.mod, go.sum    # Go dependencies

Setup
Install Go (>= 1.24)
Install MongoDB and ensure it's running locally on mongodb://localhost:27017
Clone the repository
Set environment variables (e.g., SECRET_KEY for JWT)
Install dependencies:
go mod tidy

Run the server:
go run main.go

API Endpoints
POST /users/signup — Register a new user
POST /users/login — Login and get JWT
GET /foods — List foods
POST /foods — Create food
PATCH /foods/:food_id — Update food
... (see routes for all endpoints)
Authentication
Protected routes require a JWT token in the token header.

Models
See models for all data structures.

License
MIT
