package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	// PERBAIKAN #1: Impor driver MySQL
	// Tanda underscore (_) berarti kita mengimpor ini untuk "side effect"
	// yaitu mendaftarkan driver "mysql" ke paket database/sql.
	_ "github.com/go-sql-driver/mysql"
)

// Kita tidak perlu 'ConnectDatabase' mengembalikan *sql.DB
// jika kita menyimpannya di variabel global 'DB'.
// Mari kita kembalikan ke desain awal agar lebih mudah dikelola.
var DB *sql.DB

func ConnectDatabase() {
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	// PERBAIKAN #2: Tambahkan port ':3306' setelah host
	// Format: user:password@tcp(host:port)/dbname
	dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?parseTime=true", dbUser, dbPassword, dbHost, dbName)

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("❌ Gagal Konek Database (sql.Open): %v", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatalf("❌ Database tidak merespon (Ping): %v", err)
	}

	fmt.Println("✅ Database Connected Successfully!")
}
