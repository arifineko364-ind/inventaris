package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func handlerTransaksiList(w http.ResponseWriter, r *http.Request) {
	_, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := db.Query(`
        SELECT t.id_transaksi, t.tanggal, b.kode_barang, b.nama_barang,
               t.jenis, t.jumlah, t.harga_satuan, IFNULL(t.keterangan,'')
        FROM transaksi_stok t
        JOIN barang b ON t.id_barang = b.id_barang
        ORDER BY t.id_transaksi DESC LIMIT 30`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Trx struct {
		ID          int    `json:"id_transaksi"`
		Tanggal     string `json:"tanggal"`
		KodeBarang  string `json:"kode_barang"`
		NamaBarang  string `json:"nama_barang"`
		Jenis       string `json:"jenis"`
		Jumlah      int    `json:"jumlah"`
		HargaSatuan int    `json:"harga_satuan"`
		Keterangan  string `json:"keterangan"`
	}

	list := []Trx{}
	for rows.Next() {
		var t Trx
		rows.Scan(&t.ID, &t.Tanggal, &t.KodeBarang, &t.NamaBarang,
			&t.Jenis, &t.Jumlah, &t.HargaSatuan, &t.Keterangan)
		list = append(list, t)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func handlerTransaksiCreate(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if u.Peran == "manajer" {
		http.Error(w, "Forbidden: manajer read-only", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()

	idBarang, err := strconv.Atoi(r.FormValue("id_barang"))
	if err != nil || idBarang <= 0 {
		http.Error(w, "id_barang harus angka > 0", http.StatusBadRequest)
		return
	}
	jumlah, err := strconv.Atoi(r.FormValue("jumlah"))
	if err != nil || jumlah <= 0 {
		http.Error(w, "jumlah harus angka > 0", http.StatusBadRequest)
		return
	}
	jenis := r.FormValue("jenis")
	if jenis != "MASUK" && jenis != "KELUAR" {
		http.Error(w, "jenis harus MASUK atau KELUAR", http.StatusBadRequest)
		return
	}
	keterangan := r.FormValue("keterangan")

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	var stok, harga int
	err = tx.QueryRow(`SELECT stok,harga_satuan FROM barang WHERE id_barang=?`,
		idBarang).Scan(&stok, &harga)
	if err == sql.ErrNoRows {
		http.Error(w, "Barang tidak ditemukan", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if jenis == "KELUAR" && jumlah > stok {
		http.Error(w, "Stok tidak cukup (tersedia "+strconv.Itoa(stok)+")",
			http.StatusBadRequest)
		return
	}

	tanggal := time.Now().Format("2006-01-02")
	_, err = tx.Exec(`INSERT INTO transaksi_stok
        (id_barang,id_pengguna,tanggal,jenis,jumlah,harga_satuan,keterangan)
        VALUES (?,?,?,?,?,?,?)`,
		idBarang, u.ID, tanggal, jenis, jumlah, harga, keterangan)
	if err != nil {
		http.Error(w, "Gagal simpan transaksi: "+err.Error(),
			http.StatusInternalServerError)
		return
	}

	if jenis == "MASUK" {
		tx.Exec(`UPDATE barang SET stok=stok+? WHERE id_barang=?`, jumlah, idBarang)
	} else {
		tx.Exec(`UPDATE barang SET stok=stok-? WHERE id_barang=?`, jumlah, idBarang)
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Commit gagal: "+err.Error(), http.StatusInternalServerError)
		return
	}
	committed = true

	logActivity("TRANSAKSI " + jenis + " " + strconv.Itoa(jumlah) +
		" unit id_barang=" + strconv.Itoa(idBarang) + " oleh " + u.Username)

	stokSesudah := stok + jumlah
	if jenis == "KELUAR" {
		stokSesudah = stok - jumlah
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "ok",
		"id_barang":    idBarang,
		"jenis":        jenis,
		"jumlah":       jumlah,
		"stok_sebelum": stok,
		"stok_sesudah": stokSesudah,
		"tanggal":      tanggal,
	})
}
