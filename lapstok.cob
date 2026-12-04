       IDENTIFICATION DIVISION.
       PROGRAM-ID. LAPSTOK.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT FILE-STOK ASSIGN TO "data/stok_record.dat"
               ORGANIZATION IS LINE SEQUENTIAL.
           SELECT FILE-LAPORAN ASSIGN TO "output/laporan_stok.txt"
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD  FILE-STOK.
       01  STOK-REC.
           05 SR-KODE      PIC X(8).
           05 SR-NAMA      PIC X(24).
           05 SR-KATEGORI  PIC X(16).
           05 SR-STOK      PIC 9(6).
           05 SR-MIN       PIC 9(6).
           05 SR-HARGA     PIC 9(9).
           05 SR-NILAI     PIC 9(12).
           05 SR-STATUS    PIC X(8).

       FD  FILE-LAPORAN.
       01  LAP-REC         PIC X(100).

             WORKING-STORAGE SECTION.
       01  WS-EOF          PIC X VALUE 'N'.
       01  WS-KAT-NOW      PIC X(16) VALUE SPACES.
       01  WS-STOK-KAT     PIC 9(8) VALUE 0.
       01  WS-NILAI-KAT    PIC 9(14) VALUE 0.
       01  WS-TOT-STOK     PIC 9(10) VALUE 0.
       01  WS-TOT-NILAI    PIC 9(16) VALUE 0.
       01  WS-CNT-AMAN     PIC 9(6) VALUE 0.
       01  WS-CNT-MENIPIS  PIC 9(6) VALUE 0.
       01  WS-CNT-HABIS    PIC 9(6) VALUE 0.
       01  WS-LINE         PIC X(100).
       
       *> Variabel format untuk mencetak angka dan teks
       01  WS-FMT-STOK     PIC Z(5)9.
       01  WS-FMT-NILAI    PIC Z(11)9.
       01  WS-FMT-TOT-STOK PIC Z(9)9.
       01  WS-FMT-TOT-NILAI PIC Z(15)9.
       01  WS-FMT-KODE     PIC X(8).
       01  WS-FMT-NAMA     PIC X(24).
       01  WS-FMT-STATUS   PIC X(8).

       PROCEDURE DIVISION.
       MAIN.
           OPEN INPUT FILE-STOK
           OPEN OUTPUT FILE-LAPORAN

           MOVE "============================================================" TO LAP-REC
           WRITE LAP-REC
           MOVE "           LAPORAN STOK PERSEDIAAN (COBOL)            " TO LAP-REC
           WRITE LAP-REC
           MOVE "============================================================" TO LAP-REC
           WRITE LAP-REC

           PERFORM UNTIL WS-EOF = 'Y'
               READ FILE-STOK
                   AT END MOVE 'Y' TO WS-EOF
                   NOT AT END PERFORM PROSES-RECORD
               END-READ
           END-PERFORM

           PERFORM TUTUP-KATEGORI

           MOVE "------------------------------------------------------------" TO LAP-REC
           WRITE LAP-REC
           MOVE WS-TOT-STOK TO WS-FMT-TOT-STOK
           MOVE SPACES TO WS-LINE
           STRING "TOTAL KESELURUHAN STOK : " WS-FMT-TOT-STOK
               DELIMITED BY SIZE INTO WS-LINE
           MOVE WS-LINE TO LAP-REC
           WRITE LAP-REC
           
           MOVE WS-TOT-NILAI TO WS-FMT-TOT-NILAI
           MOVE SPACES TO WS-LINE
           STRING "TOTAL NILAI PERSEDIAAN : Rp " WS-FMT-TOT-NILAI
               DELIMITED BY SIZE INTO WS-LINE
           MOVE WS-LINE TO LAP-REC
           WRITE LAP-REC
                 MOVE "------------------------------------------------------------" TO LAP-REC
           WRITE LAP-REC
           MOVE "RINGKASAN STATUS:" TO LAP-REC
           WRITE LAP-REC
           
           MOVE SPACES TO WS-LINE
           MOVE WS-CNT-AMAN TO WS-FMT-STOK
           STRING "  AMAN    : " WS-FMT-STOK DELIMITED BY SIZE INTO WS-LINE
           MOVE WS-LINE TO LAP-REC
           WRITE LAP-REC
           
           MOVE SPACES TO WS-LINE
           MOVE WS-CNT-MENIPIS TO WS-FMT-STOK
           STRING "  MENIPIS : " WS-FMT-STOK DELIMITED BY SIZE INTO WS-LINE
           MOVE WS-LINE TO LAP-REC
           WRITE LAP-REC
           
           MOVE SPACES TO WS-LINE
           MOVE WS-CNT-HABIS TO WS-FMT-STOK
           STRING "  HABIS   : " WS-FMT-STOK DELIMITED BY SIZE INTO WS-LINE
           MOVE WS-LINE TO LAP-REC
           WRITE LAP-REC

           CLOSE FILE-STOK FILE-LAPORAN
           STOP RUN.

             PROSES-RECORD.
           IF SR-KATEGORI NOT = WS-KAT-NOW
               PERFORM TUTUP-KATEGORI
               MOVE SR-KATEGORI TO WS-KAT-NOW
               
               *> Cetak Judul Kategori
               MOVE SPACES TO WS-LINE
               STRING "KATEGORI: " FUNCTION TRIM(WS-KAT-NOW) 
                   DELIMITED BY SIZE INTO WS-LINE
               MOVE WS-LINE TO LAP-REC
               WRITE LAP-REC
               
               MOVE "------------------------------------------------------------" TO LAP-REC
               WRITE LAP-REC
           END-IF

           *> Pindahkan data ke variabel format agar rapi
           MOVE SR-KODE TO WS-FMT-KODE
           MOVE SR-NAMA TO WS-FMT-NAMA
           MOVE SR-STOK TO WS-FMT-STOK
           MOVE SR-NILAI TO WS-FMT-NILAI
           MOVE SR-STATUS TO WS-FMT-STATUS

           *> Susun baris laporan (rata kiri untuk teks, rata kanan untuk angka)
           MOVE SPACES TO WS-LINE
           STRING "  " WS-FMT-KODE " " 
                  WS-FMT-NAMA " stok=" WS-FMT-STOK
                  " nilai=Rp " WS-FMT-NILAI 
                  " [" WS-FMT-STATUS "]"
               DELIMITED BY SIZE INTO WS-LINE
               
           MOVE WS-LINE TO LAP-REC
           WRITE LAP-REC

           *> Tambahkan ke subtotal dan total
           ADD SR-STOK TO WS-STOK-KAT
           ADD SR-NILAI TO WS-NILAI-KAT
           ADD SR-STOK TO WS-TOT-STOK
           ADD SR-NILAI TO WS-TOT-NILAI

           *> Hitung status
           EVALUATE SR-STATUS(1:8)
               WHEN "AMAN    " ADD 1 TO WS-CNT-AMAN
               WHEN "MENIPIS " ADD 1 TO WS-CNT-MENIPIS
               WHEN "HABIS   " ADD 1 TO WS-CNT-HABIS
           END-EVALUATE.

       TUTUP-KATEGORI.
           IF WS-KAT-NOW NOT = SPACES
               MOVE WS-STOK-KAT TO WS-FMT-STOK
               MOVE WS-NILAI-KAT TO WS-FMT-NILAI
               
               MOVE SPACES TO WS-LINE
               STRING "  Subtotal " FUNCTION TRIM(WS-KAT-NOW) 
                      ": stok=" WS-FMT-STOK 
                      "  nilai=Rp " WS-FMT-NILAI
                   DELIMITED BY SIZE INTO WS-LINE
               MOVE WS-LINE TO LAP-REC
               WRITE LAP-REC
               
               MOVE SPACES TO LAP-REC
               WRITE LAP-REC
               
               MOVE 0 TO WS-STOK-KAT
               MOVE 0 TO WS-NILAI-KAT
           END-IF.
           