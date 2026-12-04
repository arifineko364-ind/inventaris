#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define INIT_CAP 16

typedef struct {
    int id_barang;
    char kode[16];
    char nama[64];
    char kategori[32];
    int stok;
    int stok_minimum;
    int harga_satuan;
} Barang;

typedef struct {
    int id_transaksi;
    char tanggal[16];
    int id_barang;
    char jenis[8];
    int jumlah;
} Transaksi;

typedef struct {
    int total_masuk, total_keluar, stok_akhir, selisih, nilai_persediaan, reorder;
    char status[10];
} Hasil;

/* Dynamic array */
typedef struct {
    void *data;
    int count;
    int capacity;
    size_t elem;
} DynArr;

static void arr_init(DynArr *a, size_t elem) {
    a->capacity = INIT_CAP;
    a->count = 0;
    a->elem = elem;
    a->data = calloc(a->capacity, elem);
    if (!a->data) { fprintf(stderr, "[C] calloc gagal\n"); exit(1); }
}

static void* arr_push(DynArr *a) {
    if (a->count >= a->capacity) {
        int nc = a->capacity * 2;
        void *p = realloc(a->data, nc * a->elem);
        if (!p) { fprintf(stderr, "[C] realloc gagal\n"); exit(1); }
        a->data = p;
        a->capacity = nc;
    }
    void *slot = (char*)a->data + a->count * a->elem;
    a->count++;
    return slot;
}

static void arr_free(DynArr *a) { free(a->data); a->data = NULL; }

/* Ambil kolom ke-n dari CSV line (sederhana, tanpa quote) */
static char* field(char *line, int n) {
    static char buf[256];
    int col = 0;
    char *p = line;
    while (col < n && *p) {
        if (*p == ',') col++;
        p++;
    }
    int i = 0;
    while (*p && *p != ',' && *p != '\n' && *p != '\r' && i < 255)
        buf[i++] = *p++;
    buf[i] = 0;
    return buf;
}

int main(int argc, char *argv[]) {
    if (argc < 3) {
        fprintf(stderr, "Usage: %s barang.csv transaksi.csv\n", argv[0]);
        return 2;
    }

    /* Baca barang.csv */
    FILE *fb = fopen(argv[1], "r");
    if (!fb) { fprintf(stderr, "[C] Tidak bisa buka %s\n", argv[1]); return 3; }
    char line[1024];
    fgets(line, sizeof(line), fb); /* skip header */

    DynArr barangs; arr_init(&barangs, sizeof(Barang));
    while (fgets(line, sizeof(line), fb)) {
        Barang *b = (Barang*)arr_push(&barangs);
        b->id_barang   = atoi(field(line, 0));
        strncpy(b->kode, field(line, 1), sizeof(b->kode)-1);
        strncpy(b->nama, field(line, 2), sizeof(b->nama)-1);
        strncpy(b->kategori, field(line, 3), sizeof(b->kategori)-1);
        b->stok        = atoi(field(line, 4));
        b->stok_minimum= atoi(field(line, 5));
        b->harga_satuan= atoi(field(line, 6));
    }
    fclose(fb);

    /* Baca transaksi.csv */
    FILE *ft = fopen(argv[2], "r");
    if (!ft) { fprintf(stderr, "[C] Tidak bisa buka %s\n", argv[2]); arr_free(&barangs); return 3; }
    fgets(line, sizeof(line), ft);

    DynArr trans; arr_init(&trans, sizeof(Transaksi));
    while (fgets(line, sizeof(line), ft)) {
        Transaksi *t = (Transaksi*)arr_push(&trans);
        t->id_transaksi = atoi(field(line, 0));
        strncpy(t->tanggal, field(line, 1), sizeof(t->tanggal)-1);
        t->id_barang    = atoi(field(line, 2));
        strncpy(t->jenis, field(line, 3), sizeof(t->jenis)-1);
        t->jumlah       = atoi(field(line, 4));
    }
    fclose(ft);

    /* Alokasi hasil */
    Hasil *hasil = calloc(barangs.count, sizeof(Hasil));
    if (!hasil) { fprintf(stderr, "[C] calloc hasil gagal\n"); return 1; }

    /* Hitung */
    for (int i = 0; i < barangs.count; i++) {
        Barang *b = (Barang*)barangs.data + i;
        int masuk = 0, keluar = 0;
        for (int j = 0; j < trans.count; j++) {
            Transaksi *t = (Transaksi*)trans.data + j;
            if (t->id_barang != b->id_barang) continue;
            if (strcmp(t->jenis, "MASUK") == 0) masuk += t->jumlah;
            else if (strcmp(t->jenis, "KELUAR") == 0) keluar += t->jumlah;
        }
        int stok_akhir = masuk - keluar;
        if (stok_akhir < 0) stok_akhir = 0;
        int selisih = stok_akhir - b->stok;
        int nilai = stok_akhir * b->harga_satuan;
        int reorder = 0;
        const char *status;
        if (stok_akhir == 0) { status = "HABIS"; reorder = 2 * b->stok_minimum - stok_akhir; }
        else if (stok_akhir <= b->stok_minimum) { status = "MENIPIS"; reorder = 2 * b->stok_minimum - stok_akhir; }
        else status = "AMAN";

        hasil[i].total_masuk = masuk;
        hasil[i].total_keluar = keluar;
        hasil[i].stok_akhir = stok_akhir;
        hasil[i].selisih = selisih;
        hasil[i].nilai_persediaan = nilai;
        hasil[i].reorder = reorder;
        strncpy(hasil[i].status, status, sizeof(hasil[i].status)-1);
    }

    /* Tulis hasil_c.csv */
    FILE *fc = fopen("data/hasil_c.csv", "w");
    if (!fc) { fprintf(stderr, "[C] Tidak bisa tulis hasil_c.csv\n"); return 4; }
    fprintf(fc, "id_barang,total_masuk,total_keluar,stok_akhir,selisih,nilai_persediaan,status,jumlah_reorder\n");
    for (int i = 0; i < barangs.count; i++) {
        Barang *b = (Barang*)barangs.data + i;
        fprintf(fc, "%d,%d,%d,%d,%d,%d,%s,%d\n",
            b->id_barang, hasil[i].total_masuk, hasil[i].total_keluar,
            hasil[i].stok_akhir, hasil[i].selisih, hasil[i].nilai_persediaan,
            hasil[i].status, hasil[i].reorder);
    }
    fclose(fc);

    /* --- MULAI PERBAIKAN FORMAT FIXED-WIDTH --- */
    
    FILE *fdat = fopen("data/stok_record.dat", "w");
    if (!fdat) { fprintf(stderr, "[C] Tidak bisa tulis stok_record.dat\n"); return 5; }

    /* Bubble sort per kategori */
    for (int i = 0; i < barangs.count - 1; i++) {
        for (int j = 0; j < barangs.count - i - 1; j++) {
            Barang *a = (Barang*)barangs.data + j;
            Barang *c = (Barang*)barangs.data + j + 1;
            if (strcmp(a->kategori, c->kategori) > 0) {
                Barang tmp = *a; *a = *c; *c = tmp;
                Hasil th = hasil[j]; hasil[j] = hasil[j+1]; hasil[j+1] = th;
            }
        }
    }

    char buf_kode[9], buf_nama[25], buf_kat[17], buf_stok[7], buf_min[7], buf_harga[10], buf_nilai[13], buf_status[9];

    for (int i = 0; i < barangs.count; i++) {
        Barang *b = (Barang*)barangs.data + i;
        
        // Format Kode (Rata Kiri, Max 8)
        snprintf(buf_kode, sizeof(buf_kode), "%-8.8s", b->kode);
        
        // Format Nama (Rata Kiri, Max 24)
        snprintf(buf_nama, sizeof(buf_nama), "%-24.24s", b->nama);
        
        // Format Kategori (Rata Kiri, Max 16) -> Pastikan dipotong agar tidak menabrak kolom stok
        snprintf(buf_kat, sizeof(buf_kat), "%-16.16s", b->kategori);
        
        // Format Angka (Rata Kanan, Nol di depan)
        snprintf(buf_stok, sizeof(buf_stok), "%06d", hasil[i].stok_akhir);
        snprintf(buf_min, sizeof(buf_min), "%06d", b->stok_minimum);
        snprintf(buf_harga, sizeof(buf_harga), "%09d", b->harga_satuan);
        snprintf(buf_nilai, sizeof(buf_nilai), "%012d", hasil[i].nilai_persediaan);
        
        // Format Status (Rata Kiri, Max 8)
        snprintf(buf_status, sizeof(buf_status), "%-8.8s", hasil[i].status);
        
        // Cetak tepat 89 karakter per baris
        fprintf(fdat, "%s%s%s%s%s%s%s%s\n", buf_kode, buf_nama, buf_kat, buf_stok, buf_min, buf_harga, buf_nilai, buf_status);
    }
    fclose(fdat);

    /* --- AKHIR PERBAIKAN FORMAT FIXED-WIDTH --- */
    
    /* Cleanup */
    arr_free(&barangs);
    arr_free(&trans);
    free(hasil);

    printf("[C] Selesai. %d barang diproses.\n", barangs.count);
    return 0;
}