# Sistem Informasi Inventaris (Go + C + COBOL)

Proyek Akhir Mata Kuliah Algoritma dan Pemrograman 3 
Universitas Gunadarma

## 👥 Anggota Kelompok
1. [Nama Anggota 1] - [NPM] (Ketua - Go Utama & Integrasi)
2. [Nama Anggota 2] - [NPM] (Go - Data Master)
3. [Nama Anggota 3] - [NPM] (Go - Database & Transaksi)
4. [Nama Anggota 4] - [NPM] (C - Proses Stok)
5. [Nama Anggota 5] - [NPM] (COBOL - Laporan)
6. [Nama Anggota 6] - [NPM] (Data & Pengujian)

## 🛠️ Prasyarat
Sebelum menjalankan aplikasi, pastikan sistem sudah terinstal:
- Go (versi 1.21 atau lebih baru)
- GCC (untuk kompilasi program C)
- GnuCOBOL (untuk kompilasi program COBOL)

## 🚀 Cara Menjalankan Aplikasi

**1. Kompilasi program C dan COBOL:**
```bash
gcc -O2 -Wall -o c/proses_stok .exe/proses_stok.c
cobc -x -free -o cobol/lapstok cobol/lapstok.cob