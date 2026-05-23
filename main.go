package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Transaction struct {
	TransactionID string    `json:"transactionId"`
	Amount        int64     `json:"amount"`
	ReferenceID   string    `json:"referenceId"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
}

type CreateTransactionRequest struct {
	Amount      int64  `json:"amount" binding:"required,gt=0"`
	ReferenceID string `json:"referenceId" binding:"required"`
}

type TransactionStore struct {
	mu           sync.RWMutex
	transactions map[string]*Transaction
}

func NewTransactionStore() *TransactionStore {
	return &TransactionStore{
		transactions: make(map[string]*Transaction),
	}
}

func (s *TransactionStore) Create(tx *Transaction) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.transactions[tx.TransactionID] = tx
}

func (s *TransactionStore) Get(id string) (*Transaction, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tx, exists := s.transactions[id]
	return tx, exists
}

func (s *TransactionStore) UpdateStatus(id string, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if tx, exists := s.transactions[id]; exists {
		tx.Status = status
	}
}

func (s *TransactionStore) Stats() map[string]int {

	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := map[string]int{
		"total":      len(s.transactions),
		"processing": 0,
		"success":    0,
		"failed":     0,
	}

	for _, tx := range s.transactions {
		switch tx.Status {
		case "processing":
			stats["processing"]++

		case "success":
			stats["success"]++

		case "failed":
			stats["failed"]++
		}
	}

	return stats
}

var store = NewTransactionStore()

func generateTransactionID() string {
	return fmt.Sprintf(
		"TXN%d%d",
		time.Now().UnixNano(),
		rand.Intn(1000),
	)
}

func processTransaction(transactionID string) {

	delay := rand.Intn(4) + 2
	time.Sleep(time.Duration(delay) * time.Second)
	random := rand.Intn(100)

	if random < 80 {
		store.UpdateStatus(transactionID, "success")
	} else {
		store.UpdateStatus(transactionID, "failed")
	}
}

func createTransaction(c *gin.Context) {

	var req CreateTransactionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	transactionID := generateTransactionID()

	tx := &Transaction{
		TransactionID: transactionID,
		Amount:        req.Amount,
		ReferenceID:   req.ReferenceID,
		Status:        "processing",
		CreatedAt:     time.Now(),
	}

	store.Create(tx)

	go processTransaction(transactionID)

	c.JSON(http.StatusCreated, gin.H{
		"transactionId": transactionID,
		"status":        "processing",
	})
}

func getTransaction(c *gin.Context) {

	id := c.Param("id")

	tx, exists := store.Get(id)

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "transaction not found",
		})
		return
	}

	c.JSON(http.StatusOK, tx)
}

func getTransactionStats(c *gin.Context) {

	stats := store.Stats()

	c.JSON(http.StatusOK, stats)
}

func main() {

	rand.Seed(time.Now().UnixNano())

	router := gin.Default()

	transaction := router.Group("/transaction")
	{
		transaction.POST("/create", createTransaction)
		transaction.GET("/:id", getTransaction)
		transaction.GET("/stats", getTransactionStats)
	}

	fmt.Println("Server running on :8080")

	router.Run(":8080")
}

// Task Requirements
// Scenario
// Create a mini payment processing service. The service should:
// Accept payment requests
// Process them asynchronously
// Maintain transaction states
// Handle concurrent requests safely

// API Requirements
// Create Transaction API
// Endpoint

// POST /transaction/create

// Request
// {
// "amount": 1000,
// "referenceId": "ORD123"
// }

// Expected Behavior
// Generate unique transaction ID
// Store transaction in memory
// Initial status should be:
// "processing"
// Start async processing using goroutine
// Simulate processing delay:
// 2–5 seconds
// After processing:
// 80% chance → "success"
// 20% chance → "failed"

// Response
// {
// "transactionId": "TXN123456", "status": "processing"
// }

// Transaction Status API
// Endpoint

// GET /transaction/:id

// Response
// {
// "transactionId": "TXN123456", "amount": 1000, "referenceId": "ORD123", "status": "success"
// }

// Transaction Stats API
// Endpoint

// GET /transaction/stats

// Response
// {
// "total": 1000,
// "processing": 12,
// "success": 940,
// "failed": 48
// }

// Technical Requirements
// Gin Framework

// Use Gin for all APIs.

// Goroutines
// Transaction processing must happen asynchronously using goroutines.

// Mutex / RWMutex
// Use mutex properly to prevent race conditions.

// The transaction map/store must be concurrency-safe.

// In-Memory Store
// Use: map[string]Transaction No database allowed.
