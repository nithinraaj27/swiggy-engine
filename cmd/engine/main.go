package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"swiggy-engine/internal/dispatch"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	dsn := "postgres://admin:secret@localhost:5432/swiggy_delivery?sslmode=disable"

	fmt.Println("⏳ Connecting to the PostgreSQL instances...")

	db, err := sql.Open("pgx", dsn)

	if err != nil {
		fmt.Printf("❌ Failed to initialize connection pool mapping: %v\n", err)
		os.Exit(1)
	}

	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxIdleTime(5 * time.Minute)

	if err = db.Ping(); err != nil {
		fmt.Printf("❌ Database unreachable! Make sure your Docker container is running: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("🔌 Database handshakes validated successfully!")

	dbRepo := dispatch.NewRepository(db)

	orderQueue := make(chan dispatch.Order, 100)

	dispatch.StartWorkerPool(3, orderQueue, dbRepo)

	controller := dispatch.NewHandler(dbRepo, orderQueue)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/orders", controller.CreateOrderHandler)
	mux.HandleFunc("/api/v1/orders/track", controller.TrackOrderHandler)

	fmt.Println("🚀 Swiggy Engine Core is live on port :8080!")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Printf("❌ Server failed to start :: %v\n", err)
	}

}
