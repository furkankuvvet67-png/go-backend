package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go-backend/internal/cache"
	"go-backend/models"
	"go-backend/services"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

// ------------------ Metrics ------------------
var (
	httpRequestsTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
	)
)

// ------------------ Server ------------------
type Server struct {
	router             *mux.Router
	logger             *zap.Logger
	metrics            prometheus.Registerer
	userService        *services.UserService
	transactionService *services.TransactionService
	balanceService     *services.BalanceService
	cache              *cache.RedisCache
}

// NewServer creates a new Server instance
func NewServer(
	userSvc *services.UserService,
	txSvc *services.TransactionService,
	balSvc *services.BalanceService,
	redisCache *cache.RedisCache,
) *Server {
	logger, _ := zap.NewProduction()

	s := &Server{
		router:             mux.NewRouter(),
		logger:             logger,
		metrics:            prometheus.DefaultRegisterer,
		userService:        userSvc,
		transactionService: txSvc,
		balanceService:     balSvc,
		cache:              redisCache,
	}

	s.registerMiddlewares()
	s.registerRoutes()

	return s
}

// Router returns the underlying mux.Router
func (s *Server) Router() *mux.Router {
	return s.router
}

// Run starts the HTTP server
func (s *Server) Run(addr string) error {
	s.logger.Info("Starting server", zap.String("addr", addr))
	return http.ListenAndServe(addr, s.router)
}

// ------------------ Middlewares ------------------
func (s *Server) registerMiddlewares() {
	s.router.Use(s.corsMiddleware)
	s.router.Use(s.recoveryMiddleware)
	s.router.Use(s.metricsMiddleware)
	s.router.Use(s.timingMiddleware)
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				s.logger.Error("panic recovered", zap.Any("err", err))
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpRequestsTotal.Inc()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) timingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Info("request duration", zap.String("path", r.URL.Path), zap.Duration("duration", time.Since(start)))
	})
}

// ------------------ Routes ------------------
func (s *Server) registerRoutes() {
	// Users
	s.router.HandleFunc("/users", s.handleGetUsers).Methods("GET")
	s.router.HandleFunc("/users/{id}", s.handleGetUserByID).Methods("GET")
	s.router.HandleFunc("/users/{id}", s.handleUpdateUser).Methods("PUT")
	s.router.HandleFunc("/users/{id}", s.handleDeleteUser).Methods("DELETE")

	// Transactions
	s.router.HandleFunc("/transactions", s.handleTransactionHistory).Methods("GET")
	s.router.HandleFunc("/transactions/{id}", s.handleTransactionByID).Methods("GET")
	s.router.HandleFunc("/credit", s.handleCredit).Methods("POST")
	s.router.HandleFunc("/debit", s.handleDebit).Methods("POST")
	s.router.HandleFunc("/transfer", s.handleTransfer).Methods("POST")
	s.router.HandleFunc("/transactions/batch", s.handleBatchTransactions).Methods("POST")
	s.router.HandleFunc("/transactions/schedule", s.handleScheduleTransaction).Methods("POST")

	// Balances
	s.router.HandleFunc("/balance/current", s.handleCurrentBalance).Methods("GET")
	s.router.HandleFunc("/balance/historical", s.handleHistoricalBalances).Methods("GET")
	s.router.HandleFunc("/balance/at-time", s.handleBalanceAtTime).Methods("GET")

	// Metrics
	s.router.Handle("/metrics", promhttp.Handler())
}

// ------------------ User Handlers ------------------
func (s *Server) handleGetUsers(w http.ResponseWriter, r *http.Request) {
	cacheKey := "users:all"
	if data, err := s.cache.Get(cacheKey); err == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(data))
		return
	}

	users, err := s.userService.GetAllUsers()
	if err != nil {
		http.Error(w, "failed to fetch users", http.StatusInternalServerError)
		return
	}

	bytes, _ := json.Marshal(users)
	s.cache.Set(cacheKey, bytes, 5*time.Minute)

	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}

func (s *Server) handleGetUserByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	cacheKey := "user:" + id

	if data, err := s.cache.Get(cacheKey); err == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(data))
		return
	}

	user, err := s.userService.GetUserByID(id)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	bytes, _ := json.Marshal(user)
	s.cache.Set(cacheKey, bytes, 10*time.Minute)

	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var req map[string]string
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	updatedUser, err := s.userService.UpdateUser(
		id,
		req["username"],
		req["email"],
		req["password"],
		req["role"],
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.cache.Delete("user:" + id)
	s.cache.Delete("users:all")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedUser)
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	if err := s.userService.DeleteUser(id); err != nil {
		http.Error(w, "failed to delete user", http.StatusInternalServerError)
		return
	}

	s.cache.Delete("user:" + id)
	s.cache.Delete("users:all")

	w.WriteHeader(http.StatusNoContent)
}

// ------------------ Transaction Handlers ------------------
func (s *Server) handleTransactionHistory(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	cacheKey := "transactions:all"
	if userIDStr != "" {
		cacheKey = "transactions:user:" + userIDStr
	}

	if data, err := s.cache.Get(cacheKey); err == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(data))
		return
	}

	txs, err := s.transactionService.GetHistory()
	if err != nil {
		http.Error(w, "failed to fetch transactions", http.StatusInternalServerError)
		return
	}

	if userIDStr != "" {
		userID, _ := strconv.Atoi(userIDStr)
		filtered := []*models.Transaction{}
		for _, tx := range txs {
			if tx.FromUserID == userID || tx.ToUserID == userID {
				filtered = append(filtered, tx)
			}
		}
		txs = filtered
	}

	bytes, _ := json.Marshal(txs)
	s.cache.Set(cacheKey, bytes, 5*time.Minute)

	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}

func (s *Server) handleTransactionByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid transaction ID", http.StatusBadRequest)
		return
	}

	tx, err := s.transactionService.GetTransactionByID(id)
	if err != nil {
		http.Error(w, "transaction not found", http.StatusNotFound)
		return
	}

	bytes, _ := json.Marshal(tx)
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}

// ------------------ Transaction Handlers ------------------
func (s *Server) handleCredit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID   int     `json:"user_id"`
		Amount   float64 `json:"amount"`
		Currency string  `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	tx, err := s.transactionService.Credit(req.UserID, req.Amount, req.Currency, idempotencyKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Invalidate cache
	s.cache.Delete("transactions:all")
	s.cache.Delete("transactions:user:" + strconv.Itoa(req.UserID))
	s.cache.Delete("balance:user:" + strconv.Itoa(req.UserID))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tx)
}

func (s *Server) handleDebit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID   int     `json:"user_id"`
		Amount   float64 `json:"amount"`
		Currency string  `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	tx, err := s.transactionService.Debit(req.UserID, req.Amount, req.Currency, idempotencyKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Invalidate cache
	s.cache.Delete("transactions:all")
	s.cache.Delete("transactions:user:" + strconv.Itoa(req.UserID))
	s.cache.Delete("balance:user:" + strconv.Itoa(req.UserID))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tx)
}

func (s *Server) handleBatchTransactions(w http.ResponseWriter, r *http.Request) {
	var reqs []struct {
		FromID   int     `json:"from_id"`
		ToID     int     `json:"to_id"`
		Amount   float64 `json:"amount"`
		Currency string  `json:"currency"`
		Type     string  `json:"type"` // "credit", "debit", "transfer"
	}
	if err := json.NewDecoder(r.Body).Decode(&reqs); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	processed := make([]*models.Transaction, 0, len(reqs))
	for _, tx := range reqs {
		var t *models.Transaction
		var err error

		switch tx.Type {
		case "credit":
			t, err = s.transactionService.Credit(tx.ToID, tx.Amount, tx.Currency, "")
		case "debit":
			t, err = s.transactionService.Debit(tx.FromID, tx.Amount, tx.Currency, "")
		case "transfer":
			t, err = s.transactionService.Transfer(tx.FromID, tx.ToID, tx.Amount, tx.Currency, "")
		default:
			err = errors.New("invalid transaction type")
		}

		if err != nil {
			t = &models.Transaction{
				FromUserID: tx.FromID,
				ToUserID:   tx.ToID,
				Amount:     tx.Amount,
				Currency:   tx.Currency,
				Type:       tx.Type,
				Status:     models.StatusFailed,
				CreatedAt:  time.Now(),
			}
		}

		processed = append(processed, t)
	}

	s.cache.Delete("transactions:all")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(processed)
}

func (s *Server) handleTransfer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FromID   int     `json:"from_user_id"`
		ToID     int     `json:"to_user_id"`
		Amount   float64 `json:"amount"`
		Currency string  `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	tx, err := s.transactionService.Transfer(req.FromID, req.ToID, req.Amount, req.Currency, idempotencyKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Invalidate cache
	s.cache.Delete("transactions:all")
	s.cache.Delete("transactions:user:" + strconv.Itoa(req.FromID))
	s.cache.Delete("transactions:user:" + strconv.Itoa(req.ToID))
	s.cache.Delete("balance:user:" + strconv.Itoa(req.FromID))
	s.cache.Delete("balance:user:" + strconv.Itoa(req.ToID))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tx)
}

func (s *Server) handleScheduleTransaction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FromID   int       `json:"from_user_id"`
		ToID     int       `json:"to_user_id"`
		Amount   float64   `json:"amount"`
		Currency string    `json:"currency"`
		Type     string    `json:"type"` // credit, debit, transfer
		Time     time.Time `json:"scheduled_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")

	tx, err := s.transactionService.ScheduleTransaction(req.FromID, req.ToID, req.Amount, req.Currency, req.Time, req.Type, idempotencyKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tx)
}

// ------------------ Balance Handlers ------------------
func (s *Server) handleCurrentBalance(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	balance, err := s.balanceService.GetCurrentBalance(userID)
	if err != nil {
		http.Error(w, "failed to fetch balance", http.StatusInternalServerError)
		return
	}

	bytes, _ := json.Marshal(balance)
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}

func (s *Server) handleHistoricalBalances(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	history, err := s.balanceService.GetHistoricalBalances(userID)
	if err != nil {
		http.Error(w, "failed to fetch historical balances", http.StatusInternalServerError)
		return
	}

	bytes, _ := json.Marshal(history)
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}

func (s *Server) handleBalanceAtTime(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	timeStr := r.URL.Query().Get("time")
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		http.Error(w, "invalid time format", http.StatusBadRequest)
		return
	}

	balance, err := s.balanceService.GetBalanceAtTime(userID, t)
	if err != nil {
		http.Error(w, "failed to fetch balance", http.StatusInternalServerError)
		return
	}

	bytes, _ := json.Marshal(balance)
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}
