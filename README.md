# Sistem Informasi Inventaris (Go + C + COBOL)

Proyek Akhir Mata Kuliah Algoritma dan Pemrograman 3 
Universitas Gunadarma
Kelompok 5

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
