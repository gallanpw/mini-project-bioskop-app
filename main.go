package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// Bioskop merepresentasikan model data bioskop.
type Bioskop struct {
	ID        int        `json:"id"`
	Nama      string     `json:"nama" binding:"required"`
	Lokasi    string     `json:"lokasi" binding:"required"`
	Rating    float64    `json:"rating"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

var db *sql.DB

func main() {
	// Memuat variabel lingkungan dari file .env
	err := godotenv.Load()
	if err != nil {
		// log.Fatal("Error loading .env file")
		log.Println("Error loading .env file. Assuming environment variables are set in Railway.")
	}

	// Ambil variabel dari .env
	dbHost := os.Getenv("PGHOST")
	dbPort := os.Getenv("PGPORT")
	dbUser := os.Getenv("PGUSER")
	dbPassword := os.Getenv("PGPASSWORD")
	dbName := os.Getenv("PGDATABASE")
	// dbSSLMode := os.Getenv("DB_SSLMODE")

	// Bentuk string koneksi
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s", dbHost, dbPort, dbUser, dbPassword, dbName)
	fmt.Println("Attempting to connect with:", connStr)

	// Koneksi ke database PostgreSQL
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
		// log.Fatal("Failed to open database connection:", err)
	}
	defer db.Close()

	// Cek koneksi
	err = db.Ping()
	if err != nil {
		panic(err)
		// log.Fatal("Failed to ping database:", err)
	}
	fmt.Println("Koneksi ke database berhasil!")

	// Inisialisasi router Gin
	router := gin.Default()

	// Daftarkan semua endpoint
	router.POST("/bioskop", postBioskop)
	router.GET("/bioskop", getBioskops)
	router.GET("/bioskop/:id", getBioskopByID)
	router.PUT("/bioskop/:id", updateBioskop)
	router.DELETE("/bioskop/:id", deleteBioskop)

	// Jalankan server
	// router.Run(":3000")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	router.Run(":" + port)
}

// postBioskop adalah handler untuk endpoint POST /bioskop
func postBioskop(c *gin.Context) {
	var newBioskop Bioskop

	// Binding JSON dari request body ke struct Bioskop
	if err := c.ShouldBindJSON(&newBioskop); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validasi tambahan untuk Nama dan Lokasi
	if newBioskop.Nama == "" || newBioskop.Lokasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama dan Lokasi tidak boleh kosong"})
		return
	}

	// Masukkan data bioskop ke database
	query := "INSERT INTO bioskop (nama, lokasi, rating) VALUES ($1, $2, $3) RETURNING id, created_at"
	var createdAt time.Time
	err := db.QueryRow(query, newBioskop.Nama, newBioskop.Lokasi, newBioskop.Rating).Scan(&newBioskop.ID, &createdAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data ke database"})
		return
	}
	newBioskop.CreatedAt = &createdAt

	// Kirim respons sukses
	c.JSON(http.StatusCreated, newBioskop)
}

// getBioskops adalah handler untuk endpoint GET /bioskop
func getBioskops(c *gin.Context) {
	rows, err := db.Query("SELECT id, nama, lokasi, rating, created_at, updated_at FROM bioskop WHERE deleted_at IS NULL ORDER BY created_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mendapatkan data dari database"})
		return
	}
	defer rows.Close()

	var bioskops []Bioskop
	for rows.Next() {
		var b Bioskop
		err := rows.Scan(&b.ID, &b.Nama, &b.Lokasi, &b.Rating, &b.CreatedAt, &b.UpdatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memindai data bioskop"})
			return
		}
		bioskops = append(bioskops, b)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Terjadi kesalahan saat iterasi baris"})
		return
	}

	c.JSON(http.StatusOK, bioskops)
}

// getBioskopByID adalah handler untuk endpoint GET /bioskop/:id
func getBioskopByID(c *gin.Context) {
	id := c.Param("id")
	var bioskop Bioskop
	query := "SELECT id, nama, lokasi, rating, created_at, updated_at FROM bioskop WHERE id = $1 AND deleted_at IS NULL"
	err := db.QueryRow(query, id).Scan(&bioskop.ID, &bioskop.Nama, &bioskop.Lokasi, &bioskop.Rating, &bioskop.CreatedAt, &bioskop.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bioskop tidak ditemukan"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mendapatkan detail bioskop"})
		}
		return
	}

	c.JSON(http.StatusOK, bioskop)
}

// updateBioskop adalah handler untuk endpoint PUT /bioskop/:id
func updateBioskop(c *gin.Context) {
	idStr := c.Param("id")
	var updatedData Bioskop
	if err := c.ShouldBindJSON(&updatedData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validasi input
	if updatedData.Nama == "" || updatedData.Lokasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama dan Lokasi tidak boleh kosong"})
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	now := time.Now()
	query := "UPDATE bioskop SET nama = $1, lokasi = $2, rating = $3, updated_at = $4 WHERE id = $5 AND deleted_at IS NULL RETURNING created_at"
	var createdAt sql.NullTime
	err = db.QueryRow(query, updatedData.Nama, updatedData.Lokasi, updatedData.Rating, now, id).Scan(&createdAt)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bioskop tidak ditemukan atau sudah dihapus"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data bioskop"})
		}
		return
	}

	updatedData.ID = id
	if createdAt.Valid {
		updatedData.CreatedAt = &createdAt.Time
	}
	updatedData.UpdatedAt = &now
	c.JSON(http.StatusOK, updatedData)
}

// deleteBioskop adalah handler untuk endpoint DELETE /bioskop/:id (soft delete)
func deleteBioskop(c *gin.Context) {
	id := c.Param("id")
	now := time.Now()

	result, err := db.Exec("UPDATE bioskop SET deleted_at = $1 WHERE id = $2 AND deleted_at IS NULL", now, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus bioskop"})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memeriksa baris yang terpengaruh"})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bioskop tidak ditemukan atau sudah dihapus"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Bioskop berhasil dihapus (soft delete)"})
}
