package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// Bioskop merepresentasikan model data bioskop.
type Bioskop struct {
	ID     int     `json:"id"`
	Nama   string  `json:"nama" binding:"required"`
	Lokasi string  `json:"lokasi" binding:"required"`
	Rating float64 `json:"rating"`
}

var db *sql.DB

func main() {
	// Memuat variabel lingkungan dari file .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Ambil variabel dari .env
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbSSLMode := os.Getenv("DB_SSLMODE")

	// Bentuk string koneksi
	connStr := fmt.Sprintf("user=%s password=%s dbname=%s sslmode=%s", dbUser, dbPassword, dbName, dbSSLMode)

	// Koneksi ke database PostgreSQL
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Cek koneksi
	err = db.Ping()
	if err != nil {
		panic(err)
	}
	fmt.Println("Koneksi ke database berhasil!")

	// Inisialisasi router Gin
	router := gin.Default()

	// Endpoint untuk menambahkan bioskop baru
	router.POST("/bioskop", postBioskop)

	// Jalankan server
	router.Run(":8080")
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
	query := "INSERT INTO bioskop (nama, lokasi, rating) VALUES ($1, $2, $3) RETURNING id"
	err := db.QueryRow(query, newBioskop.Nama, newBioskop.Lokasi, newBioskop.Rating).Scan(&newBioskop.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data ke database"})
		return
	}

	// Kirim respons sukses
	c.JSON(http.StatusCreated, newBioskop)
}
