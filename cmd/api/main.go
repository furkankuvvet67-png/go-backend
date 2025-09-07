package main

import (
	"log"
	"net/http"

	"go-backend/internal/cache"
	"go-backend/repository"
	"go-backend/server"
	"go-backend/services"
	"go-backend/tracing"
)

func main() {
	// ---------------- Tracing ----------------
	shutdown := tracing.InitTracer("go-backend")
	defer shutdown() // clean up tracer on exit

	// ---------------- Redis Cache ----------------
	redisCache := cache.NewRedisCache("localhost:6379", "", 0)

	// ---------------- Repositories ----------------
	userRepo := repository.NewInMemoryUserRepository()
	balanceRepo := repository.NewInMemoryBalanceRepository()
	transactionRepo := repository.NewInMemoryTransactionRepository()

	// ---------------- Services ----------------
	userService := services.NewUserService(userRepo)
	balanceService := services.NewBalanceService(balanceRepo)
	transactionService := services.NewTransactionService(transactionRepo, redisCache)

	// ---------------- Server ----------------
	srv := server.NewServer(userService, transactionService, balanceService, redisCache)
	router := srv.Router() // Get the router from the server

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal("Server failed:", err)
	}
}
