package main

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

func initDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	schema := `
    CREATE TABLE IF NOT EXISTS pengguna (
        id_pengguna INTEGER PRIMARY KEY AUTOINCREMENT,
        username TEXT UNIQUE NOT NULL,
        password_hash TEXT NOT NULL,
        nama_lengkap TEXT,
        peran TEXT NOT NULL
    );
    CREATE TABLE IF NOT EXISTS kategori (
        id_kategori INTEGER PRIMARY KEY AUTOINCREMENT,
        nama_kategori TEXT UNIQUE NOT NULL
    );
    CREATE TABLE IF NOT EXISTS supplier (
        id_supplier INTEGER PRIMARY KEY AUTOINCREMENT,
        nama_supplier TEXT NOT NULL,
        telepon TEXT,
        alamat TEXT
    );
    CREATE TABLE IF NOT EXISTS barang (
        id_barang INTEGER PRIMARY KEY AUTOINCREMENT,
        kode_barang TEXT UNIQUE NOT NULL,
        nama_barang TEXT NOT NULL,
        id_kategori INTEGER NOT NULL,
        id_supplier INTEGER NOT NULL,
        stok INTEGER NOT NULL DEFAULT 0 CHECK (stok >= 0),
        stok_minimum INTEGER NOT NULL DEFAULT 0 CHECK (stok_minimum >= 0),
        harga_satuan INTEGER NOT NULL CHECK (harga_satuan > 0),
        status_stok TEXT DEFAULT 'AMAN',
        FOREIGN KEY (id_kategori) REFERENCES kategori(id_kategori),
        FOREIGN KEY (id_supplier) REFERENCES supplier(id_supplier)
    );
    CREATE TABLE IF NOT EXISTS transaksi_stok (
        id_transaksi INTEGER PRIMARY KEY AUTOINCREMENT,
        id_barang INTEGER NOT NULL,
        id_pengguna INTEGER NOT NULL,
        tanggal TEXT NOT NULL,
        jenis TEXT NOT NULL CHECK (jenis IN ('MASUK','KELUAR')),
        jumlah INTEGER NOT NULL CHECK (jumlah > 0),
        harga_satuan INTEGER NOT NULL,
        keterangan TEXT,
        FOREIGN KEY (id_barang) REFERENCES barang(id_barang),
        FOREIGN KEY (id_pengguna) REFERENCES pengguna(id_pengguna)
    );
    `
	_, err = db.Exec(schema)
	return db, err
}
