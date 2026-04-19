package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/lib/pq" // Driver PostgreSQL
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()
var rdb *redis.Client
var db *sql.DB

// Struktur untuk Task Queue Umum
type Task struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Payload string `json:"payload"`
	Status  string `json:"status"`
}

// Struktur untuk Request Presensi
type PresenceRequest struct {
	UserID    string  `json:"user_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func main() {
	// 1. Inisialisasi Koneksi PostgreSQL
	dbURL := os.Getenv("DB_URL")
	var err error
	db, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Gagal koneksi database: %v", err)
	}
	defer db.Close()

	// 2. Inisialisasi Koneksi Redis
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}
	rdb = redis.NewClient(&redis.Options{
		Addr: redisURL,
	})

	r := gin.Default()

	// Endpoint lama untuk testing task queue
	r.POST("/tasks", submitTask)

	// Endpoint BARU: Sistem Presensi
	r.POST("/presence", submitPresence)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "up"})
	})

	log.Println("API Gateway Presence System running on :8080")
	r.Run(":8080")
}

// Fungsi Haversine untuk menghitung jarak antara dua koordinat (dalam meter)
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // Radius bumi dalam meter
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func submitPresence(c *gin.Context) {
	var req PresenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data presensi tidak valid"})
		return
	}

	// Lokasi Target (Contoh: Titik Tengah Kampus/Kantor)
	const targetLat = -6.9829 // Sesuaikan koordinat targetmu
	const targetLon = 110.4091
	const maxRadius = 50.0 // Meter

	distance := calculateDistance(req.Latitude, req.Longitude, targetLat, targetLon)

	presenceStatus := "VALID"
	if distance > maxRadius {
		presenceStatus = "OUT_OF_RANGE"
	}

	// 1. Simpan ke Tabel Presences
	presenceID := uuid.New().String()
	_, err := db.Exec("INSERT INTO presences (id, user_id, latitude, longitude, status, distance) VALUES ($1, $2, $3, $4, $5, $6)",
		presenceID, req.UserID, req.Latitude, req.Longitude, presenceStatus, distance)

	if err != nil {
		log.Printf("Gagal simpan presensi: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// 2. Jika VALID, kirim Task ke Redis untuk proses background (Notifikasi/Generate Report)
	if presenceStatus == "VALID" {
		task := Task{
			ID:      uuid.New().String(),
			Type:    "PRESENCE_NOTIFICATION",
			Payload: fmt.Sprintf(`{"user_id":"%s", "presence_id":"%s"}`, req.UserID, presenceID), // <--- Kuncinya di sini
			Status:  "PENDING",
		}

		// Simpan task ke DB untuk monitoring
		db.Exec("INSERT INTO tasks (id, type, status, payload) VALUES ($1, $2, $3, $4)", 
    task.ID, task.Type, task.Status, task.Payload)

		// Push ke Redis
		taskData, _ := json.Marshal(task)
		rdb.LPush(ctx, "task_queue", taskData)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Data presensi diterima",
		"status":   presenceStatus,
		"distance": fmt.Sprintf("%.2f meter", distance),
	})
}

// Handler submitTask tetap sama seperti sebelumnya
func submitTask(c *gin.Context) {
	var newTask Task
	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	newTask.ID = uuid.New().String()
	newTask.Status = "PENDING"

	_, err := db.Exec("INSERT INTO tasks (id, type, status) VALUES ($1, $2, $3)",
		newTask.ID, newTask.Type, newTask.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save task to DB"})
		return
	}

	taskData, _ := json.Marshal(newTask)
	rdb.LPush(ctx, "task_queue", taskData)

	c.JSON(http.StatusAccepted, gin.H{"task_id": newTask.ID, "status": newTask.Status})
}
