package main

import (
	"database/sql"
	"fmt"
	"os"
)

// db global, dipakai semua handler
var db *sql.DB

func main() {
	os.MkdirAll("data", 0755)
	os.MkdirAll("output", 0755)

	var err error
	db, err = initDB("inventaris.db")
	if err != nil {
		fmt.Println("[FATAL] DB:", err)
		return
	}
	defer db.Close()

	if err := seedIfEmpty(db); err != nil {
		fmt.Println("[FATAL] Seed:", err)
		return
	}

	startWebServer(db)
}
