package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

type OTP struct {
	ID        int       `json:"id"`
	Phone     string    `json:"phone"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

var db *sql.DB

func main() {
	var err error

	// Load environment variables
	dbHost := getEnv("DB_HOST", "db")
	dbPort := getEnv("DB_PORT", "5432")
	dbName := getEnv("DB_NAME", "call_otp_db")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "1234567890")
	port := getEnv("PORT", "8080")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}
	defer db.Close()

	// Wait for DB to be ready
	waitForDB(15, 2*time.Second)

	// Create table if not exists
	createTable()

	// Setup router
	r := mux.NewRouter()
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from Go backend 🚀"))
	})
	r.HandleFunc("/generate-otp", generateOTP).Methods("POST")
	r.HandleFunc("/verify-otp", verifyOTP).Methods("POST")

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// Helper to get env with fallback
func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

// Wait until DB is ready
func waitForDB(retries int, delay time.Duration) {
	for i := 0; i < retries; i++ {
		err := db.Ping()
		if err == nil {
			return
		}
		log.Printf("Waiting for DB... attempt %d: %v", i+1, err)
		time.Sleep(delay)
	}
	log.Fatal("DB is not ready after multiple attempts")
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS otps (
		id SERIAL PRIMARY KEY,
		phone VARCHAR(20) NOT NULL,
		code VARCHAR(10) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		expires_at TIMESTAMP NOT NULL
	)`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}
}

func generateOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	code := fmt.Sprintf("%06d", rand.Intn(1000000))
	expiresAt := time.Now().Add(5 * time.Minute)

	_, err := db.Exec("DELETE FROM otps WHERE phone = $1", req.Phone)
	if err != nil {
		http.Error(w, "Failed to clear existing OTPs", http.StatusInternalServerError)
		return
	}

	_, err = db.Exec("INSERT INTO otps (phone, code, expires_at) VALUES ($1, $2, $3)", req.Phone, code, expiresAt)
	if err != nil {
		http.Error(w, "Failed to generate OTP", http.StatusInternalServerError)
		return
	}

	go sendCall(req.Phone, code)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "OTP sent successfully"})
}

func verifyOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var otp OTP
	err := db.QueryRow(
		"SELECT id, phone, code, created_at, expires_at FROM otps WHERE phone=$1 AND code=$2 AND expires_at>NOW() ORDER BY created_at DESC LIMIT 1",
		req.Phone, req.Code,
	).Scan(&otp.ID, &otp.Phone, &otp.Code, &otp.CreatedAt, &otp.ExpiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid or expired OTP", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	db.Exec("DELETE FROM otps WHERE id=$1", otp.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "OTP verified"})
}

func sendCall(phone, code string) {
	fmt.Println("Calling", phone, "with OTP:", code)
	// TODO: integrate SignalWire API
}