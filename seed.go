package main

import (
	"database/sql"
	"fmt"
	"math/rand"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func seedIfEmpty(db *sql.DB) error {
	var n int
	db.QueryRow("SELECT COUNT(*) FROM pengguna").Scan(&n)
	if n > 0 {
		return nil
	}

	// 3 pengguna
	users := []struct{ u, p, nama, peran string }{
		{"admin", "admin123", "Administrator Gudang", "admin"},
		{"staff", "staff123", "Staff Gudang", "staff"},
		{"manajer", "manajer123", "Manajer", "manajer"},
	}
	for _, u := range users {
		h, _ := bcrypt.GenerateFromPassword([]byte(u.p), bcrypt.DefaultCost)
		db.Exec(`INSERT INTO pengguna (username,password_hash,nama_lengkap,peran) VALUES (?,?,?,?)`,
			u.u, string(h), u.nama, u.peran)
	}

	// 6 kategori
	kategori := []string{"Alat Tulis dan Kantor", "Elektronik", "Perlengkapan Kebersihan",
		"Makanan dan Minuman", "Peralatan Laboratorium", "Suku Cadang"}
	for _, k := range kategori {
		db.Exec(`INSERT INTO kategori (nama_kategori) VALUES (?)`, k)
	}

	// 8 supplier
	suppliers := []string{"PT Sumber Kertas", "CV Elektronik Jaya", "PT Bersih Sentosa",
		"CV Pangan Makmur", "PT Lab Prima", "UD Suku Cadang", "PT Multi Niaga", "CV Aneka Supply"}
	for _, s := range suppliers {
		db.Exec(`INSERT INTO supplier (nama_supplier,telepon,alamat) VALUES (?,?,?)`,
			s, "021-5550000", "Jakarta")
	}

	// 60 barang (10 per kategori)
	rand.Seed(42)
	namaBarang := map[int][]string{
		1: {"Kertas HVS A4 70gr", "Pulpen Hitam", "Pensil 2B", "Spidol Whiteboard", "Map Plastik",
			"Stapler", "Isi Staples", "Penghapus", "Penggaris 30cm", "Buku Tulis"},
		2: {"Mouse USB", "Keyboard USB", "Monitor 21in", "Kabel HDMI", "Flashdisk 32GB",
			"Hardisk Eksternal", "Webcam HD", "Headset", "Router WiFi", "Power Strip"},
		3: {"Sapu Lantai", "Pel Lantai", "Sabun Cuci Tangan", "Tissue Gulung", "Tempat Sampah",
			"Pembersih Kaca", "Kain Lap", "Sikat WC", "Pewangi Ruangan", "Sarung Tangan"},
		4: {"Air Mineral 600ml", "Kopi Sachet", "Teh Celup", "Gula Pasir 1kg", "Biskuit",
			"Snack Keripik", "Susu UHT", "Mie Instan", "Roti Tawar", "Permen"},
		5: {"Tabung Reaksi", "Gelas Ukur 100ml", "Pipet Tetes", "Mikroskop", "Sarung Tangan Latex",
			"Masker Medis", "Kaca Preparat", "Pinset", "Rak Tabung", "Botol Reagen"},
		6: {"Baut M6", "Mur M6", "Bearing 6203", "V-Belt A", "Oli Mesin 1L",
			"Filter Udara", "Busi", "Kabel Ties", "Selang 1in", "Gasket"},
	}
	for kat := 1; kat <= 6; kat++ {
		for i, nm := range namaBarang[kat] {
			kode := fmt.Sprintf("BRG-%03d", (kat-1)*10+i+1)
			stok := 10 + rand.Intn(200)
			stokMin := 20 + rand.Intn(30)
			harga := (5000 + rand.Intn(500000)) / 100 * 100
			sup := 1 + rand.Intn(8)
			db.Exec(`INSERT INTO barang (kode_barang,nama_barang,id_kategori,id_supplier,stok,stok_minimum,harga_satuan)
                     VALUES (?,?,?,?,?,?,?)`, kode, nm, kat, sup, stok, stokMin, harga)
		}
	}

	// 120 transaksi: 60 MASUK awal + 60 KELUAR
	now := time.Now()
	for id := 1; id <= 60; id++ {
		var stok, harga int
		db.QueryRow(`SELECT stok, harga_satuan FROM barang WHERE id_barang=?`, id).Scan(&stok, &harga)
		tanggal := now.AddDate(0, -2, id%30).Format("2006-01-02")
		db.Exec(`INSERT INTO transaksi_stok (id_barang,id_pengguna,tanggal,jenis,jumlah,harga_satuan,keterangan)
                 VALUES (?,?,?,?,?,?,?)`, id, 1, tanggal, "MASUK", stok, harga, "Stok awal")
		// transaksi KELUAR (60 transaksi)
		keluar := 1 + rand.Intn(20)
		tgl2 := now.AddDate(0, -1, id%28).Format("2006-01-02")
		db.Exec(`INSERT INTO transaksi_stok (id_barang,id_pengguna,tanggal,jenis,jumlah,harga_satuan,keterangan)
                 VALUES (?,?,?,?,?,?,?)`, id, 2, tgl2, "KELUAR", keluar, harga, "Pemakaian")
		// update stok agar konsisten (stok awal - keluar, min 0)
		newStok := stok - keluar
		if newStok < 0 {
			newStok = 0
		}
		db.Exec(`UPDATE barang SET stok=? WHERE id_barang=?`, newStok, id)
	}
	fmt.Println("[SEED] Data awal berhasil dibuat.")
	return nil
}
