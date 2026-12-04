package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ---------- Handler inti integrasi Go → C → COBOL ----------
func handlerAnalisis(w http.ResponseWriter, r *http.Request) {
	_, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// [1/4] Ekspor CSV
	if err := eksporBarangCSV(db, "data/barang.csv"); err != nil {
		http.Error(w, "[1/4] ekspor barang gagal: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := eksporTransaksiCSV(db, "data/transaksi.csv"); err != nil {
		http.Error(w, "[1/4] ekspor transaksi gagal: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// [2/4] Jalankan C
	if err := runExternal("./c/proses_stok", "data/barang.csv", "data/transaksi.csv"); err != nil {
		http.Error(w, "[2/4] C gagal: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// [3/4] Jalankan COBOL
	if err := runExternal("./cobol/lapstok", "data/stok_record.dat", "output/laporan_stok.txt"); err != nil {
		http.Error(w, "[3/4] COBOL gagal: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// [4/4] Update status dari hasil C
	if err := perbaruiStatusDariCSV(db, "data/hasil_c.csv"); err != nil {
		http.Error(w, "[4/4] update status gagal: "+err.Error(), http.StatusInternalServerError)
		return
	}

	b, err := os.ReadFile("output/laporan_stok.txt")
	if err != nil {
		http.Error(w, "Laporan tidak ditemukan", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(b)
}

func handlerLaporan(w http.ResponseWriter, r *http.Request) {
	_, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	b, err := os.ReadFile("output/laporan_stok.txt")
	if err != nil {
		http.Error(w, "Belum ada laporan. Jalankan analisis dulu.", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(b)
}

// ---------- Fungsi pendukung (SAMA seperti versi console) ----------

func eksporBarangCSV(db *sql.DB, path string) error {
	rows, err := db.Query(`SELECT b.id_barang,b.kode_barang,b.nama_barang,k.nama_kategori,
        b.stok,b.stok_minimum,b.harga_satuan FROM barang b
        JOIN kategori k ON b.id_kategori=k.id_kategori ORDER BY b.id_barang`)
	if err != nil {
		return err
	}
	defer rows.Close()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	w.Write([]string{"id_barang", "kode_barang", "nama_barang", "nama_kategori",
		"stok", "stok_minimum", "harga_satuan"})
	for rows.Next() {
		var id, stok, min, harga int
		var kode, nama, kat string
		rows.Scan(&id, &kode, &nama, &kat, &stok, &min, &harga)
		w.Write([]string{strconv.Itoa(id), kode, nama, kat,
			strconv.Itoa(stok), strconv.Itoa(min), strconv.Itoa(harga)})
	}
	return nil
}

func eksporTransaksiCSV(db *sql.DB, path string) error {
	rows, err := db.Query(`SELECT id_transaksi,tanggal,id_barang,jenis,jumlah
        FROM transaksi_stok ORDER BY id_transaksi`)
	if err != nil {
		return err
	}
	defer rows.Close()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	w.Write([]string{"id_transaksi", "tanggal", "id_barang", "jenis", "jumlah"})
	for rows.Next() {
		var id, idb, jml int
		var tgl, jenis string
		rows.Scan(&id, &tgl, &idb, &jenis, &jml)
		w.Write([]string{strconv.Itoa(id), tgl, strconv.Itoa(idb), jenis, strconv.Itoa(jml)})
	}
	return nil
}

func runExternal(bin string, args ...string) error {
	abs, err := filepath.Abs(bin)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, abs, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func perbaruiStatusDariCSV(db *sql.DB, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()
	for i, rec := range records {
		if i == 0 {
			continue
		}
		if len(rec) < 8 {
			continue
		}
		idBarang, _ := strconv.Atoi(rec[0])
		status := strings.TrimSpace(rec[6])
		tx.Exec(`UPDATE barang SET status_stok=? WHERE id_barang=?`, status, idBarang)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}
