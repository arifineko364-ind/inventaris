package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"os"
)

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

func renderTemplate(w http.ResponseWriter, name string, data interface{}) {
	err := tmpl.ExecuteTemplate(w, name, data)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
	}
}

func startWebServer(db *sql.DB) {
	_ = db
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Halaman
	http.HandleFunc("/", handlerHome)
	http.HandleFunc("/login", handlerLogin)
	http.HandleFunc("/logout", handlerLogout)

	// API barang
	http.HandleFunc("/api/barang", handlerBarangList)
	http.HandleFunc("/api/barang/create", handlerBarangCreate)
	http.HandleFunc("/api/barang/update", handlerBarangUpdate)
	http.HandleFunc("/api/barang/delete", handlerBarangDelete)

	// API kategori & supplier
	http.HandleFunc("/api/kategori", handlerKategoriList)
	http.HandleFunc("/api/kategori/create", handlerKategoriCreate)
	http.HandleFunc("/api/kategori/delete", handlerKategoriDelete)
	http.HandleFunc("/api/supplier", handlerSupplierList)
	http.HandleFunc("/api/supplier/create", handlerSupplierCreate)
	http.HandleFunc("/api/supplier/delete", handlerSupplierDelete)

	// API transaksi
	http.HandleFunc("/api/transaksi", handlerTransaksiList)
	http.HandleFunc("/api/transaksi/create", handlerTransaksiCreate)

	// API analisis (INTI integrasi C + COBOL)
	http.HandleFunc("/api/analisis", handlerAnalisis)
	http.HandleFunc("/api/laporan", handlerLaporan)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server jalan di http://localhost:" + port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Println("[FATAL] Server:", err)
	}
}

func handlerHome(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	renderTemplate(w, "index.html", map[string]interface{}{"User": u})
}

func handlerLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: "user_id", Value: "", Path: "/", MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
