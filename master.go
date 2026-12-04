package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// ================= BARANG =================

func handlerBarangList(w http.ResponseWriter, r *http.Request) {
	_, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := db.Query(`
        SELECT b.id_barang, b.kode_barang, b.nama_barang, k.nama_kategori,
               s.nama_supplier, b.stok, b.stok_minimum, b.harga_satuan, b.status_stok
        FROM barang b
        JOIN kategori k ON b.id_kategori = k.id_kategori
        JOIN supplier s ON b.id_supplier = s.id_supplier
        ORDER BY b.id_barang`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Barang struct {
		ID       int    `json:"id_barang"`
		Kode     string `json:"kode_barang"`
		Nama     string `json:"nama_barang"`
		Kategori string `json:"nama_kategori"`
		Supplier string `json:"nama_supplier"`
		Stok     int    `json:"stok"`
		StokMin  int    `json:"stok_minimum"`
		Harga    int    `json:"harga_satuan"`
		Status   string `json:"status_stok"`
	}

	list := []Barang{}
	for rows.Next() {
		var b Barang
		rows.Scan(&b.ID, &b.Kode, &b.Nama, &b.Kategori, &b.Supplier,
			&b.Stok, &b.StokMin, &b.Harga, &b.Status)
		list = append(list, b)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func handlerBarangCreate(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if u.Peran == "manajer" {
		http.Error(w, "Forbidden: manajer read-only", http.StatusForbidden)
		return
	}

	r.ParseForm()
	kode := r.FormValue("kode_barang")
	nama := r.FormValue("nama_barang")
	idKat, e1 := strconv.Atoi(r.FormValue("id_kategori"))
	idSup, e2 := strconv.Atoi(r.FormValue("id_supplier"))
	stok, e3 := strconv.Atoi(r.FormValue("stok"))
	stokMin, e4 := strconv.Atoi(r.FormValue("stok_minimum"))
	harga, e5 := strconv.Atoi(r.FormValue("harga_satuan"))

	if len(kode) < 5 || kode[:4] != "BRG-" {
		http.Error(w, "Kode harus berformat BRG-nnn", http.StatusBadRequest)
		return
	}
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil {
		http.Error(w, "ID kategori/supplier/stok/harga harus angka", http.StatusBadRequest)
		return
	}
	if stok < 0 || stokMin < 0 || harga <= 0 {
		http.Error(w, "Nilai tidak valid (stok>=0, harga>0)", http.StatusBadRequest)
		return
	}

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

	res, err := tx.Exec(`INSERT INTO barang
        (kode_barang,nama_barang,id_kategori,id_supplier,stok,stok_minimum,harga_satuan)
        VALUES (?,?,?,?,?,?,?)`, kode, nama, idKat, idSup, stok, stokMin, harga)
	if err != nil {
		http.Error(w, "Gagal simpan: "+err.Error(), http.StatusBadRequest)
		return
	}
	idBarang, _ := res.LastInsertId()

	// transaksi MASUK awal
	_, err = tx.Exec(`INSERT INTO transaksi_stok
        (id_barang,id_pengguna,tanggal,jenis,jumlah,harga_satuan,keterangan)
        VALUES (?,?,date('now'),'MASUK',?,?,'Stok awal')`,
		idBarang, u.ID, stok, harga)
	if err != nil {
		http.Error(w, "Gagal transaksi awal: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	committed = true

	logActivity("TAMBAH barang " + kode + " oleh " + u.Username)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "id_barang": idBarang})
}

func handlerBarangUpdate(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil || u.Peran == "manajer" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	r.ParseForm()
	id, _ := strconv.Atoi(r.FormValue("id_barang"))
	nama := r.FormValue("nama_barang")
	stokMin, _ := strconv.Atoi(r.FormValue("stok_minimum"))
	harga, _ := strconv.Atoi(r.FormValue("harga_satuan"))

	_, err = db.Exec(`UPDATE barang SET nama_barang=?,stok_minimum=?,harga_satuan=?
        WHERE id_barang=?`, nama, stokMin, harga, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	logActivity("UBAH barang id=" + strconv.Itoa(id) + " oleh " + u.Username)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handlerBarangDelete(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil || u.Peran != "admin" {
		http.Error(w, "Forbidden: hanya admin", http.StatusForbidden)
		return
	}
	r.ParseForm()
	id, _ := strconv.Atoi(r.FormValue("id_barang"))

	var cnt int
	db.QueryRow(`SELECT COUNT(*) FROM transaksi_stok WHERE id_barang=?`, id).Scan(&cnt)
	if cnt > 0 {
		http.Error(w, "Barang sudah punya transaksi, tidak bisa dihapus",
			http.StatusBadRequest)
		return
	}
	db.Exec(`DELETE FROM barang WHERE id_barang=?`, id)
	logActivity("HAPUS barang id=" + strconv.Itoa(id) + " oleh " + u.Username)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// ================= KATEGORI =================

func handlerKategoriList(w http.ResponseWriter, r *http.Request) {
	_, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	rows, _ := db.Query(`SELECT id_kategori,nama_kategori FROM kategori ORDER BY id_kategori`)
	defer rows.Close()
	type K struct {
		ID   int    `json:"id_kategori"`
		Nama string `json:"nama_kategori"`
	}
	list := []K{}
	for rows.Next() {
		var k K
		rows.Scan(&k.ID, &k.Nama)
		list = append(list, k)
	}
	json.NewEncoder(w).Encode(list)
}

func handlerKategoriCreate(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil || u.Peran == "manajer" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	r.ParseForm()
	nama := r.FormValue("nama_kategori")
	if nama == "" {
		http.Error(w, "Nama wajib diisi", http.StatusBadRequest)
		return
	}
	_, err = db.Exec(`INSERT INTO kategori (nama_kategori) VALUES (?)`, nama)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handlerKategoriDelete(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil || u.Peran != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	r.ParseForm()
	id, _ := strconv.Atoi(r.FormValue("id_kategori"))
	var cnt int
	db.QueryRow(`SELECT COUNT(*) FROM barang WHERE id_kategori=?`, id).Scan(&cnt)
	if cnt > 0 {
		http.Error(w, "Kategori masih dipakai barang", http.StatusBadRequest)
		return
	}
	db.Exec(`DELETE FROM kategori WHERE id_kategori=?`, id)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// ================= SUPPLIER =================

func handlerSupplierList(w http.ResponseWriter, r *http.Request) {
	_, err := currentUser(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	rows, _ := db.Query(`SELECT id_supplier,nama_supplier,telepon,alamat FROM supplier ORDER BY id_supplier`)
	defer rows.Close()
	type S struct {
		ID      int    `json:"id_supplier"`
		Nama    string `json:"nama_supplier"`
		Telepon string `json:"telepon"`
		Alamat  string `json:"alamat"`
	}
	list := []S{}
	for rows.Next() {
		var s S
		rows.Scan(&s.ID, &s.Nama, &s.Telepon, &s.Alamat)
		list = append(list, s)
	}
	json.NewEncoder(w).Encode(list)
}

func handlerSupplierCreate(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil || u.Peran == "manajer" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	r.ParseForm()
	_, err = db.Exec(`INSERT INTO supplier (nama_supplier,telepon,alamat) VALUES (?,?,?)`,
		r.FormValue("nama_supplier"), r.FormValue("telepon"), r.FormValue("alamat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handlerSupplierDelete(w http.ResponseWriter, r *http.Request) {
	u, err := currentUser(r)
	if err != nil || u.Peran != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	r.ParseForm()
	id, _ := strconv.Atoi(r.FormValue("id_supplier"))
	db.Exec(`DELETE FROM supplier WHERE id_supplier=?`, id)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
