# gogit-cleaner (Go Git Branch Cleaner)

`gogit-cleaner` adalah tools CLI untuk cleaning branch lokal di Git yang sudah di-merge ke branch utama secara otomatis dan aman.

## Fitur Utama

- **Otomatis**: Menemukan semua branch lokal yang sudah di-merge.
- **Aman**: Fitur `--dry-run` untuk melihat simulasi sebelum hapus permanen.
- **Fleksibel**: Bisa menentukan branch tujuan (default: `main`).
- **Standard**: Dibangun dengan standard Go tanpa dependensi eksternal yang besar.

## Cara Penggunaan

Gunakan perintah `go run` atau build menjadi binary.

### 1. Simulasi (Dry Run)
Preview branch mana saja yang akan dihapus:
```bash
go run cmd/gogit-cleaner/main.go --dry-run
```

### 2. Hapus Cabang yang Sudah Ter-merge
Menghapus semua branch lokal yang sudah di-merge ke branch `main`:
```bash
go run cmd/gogit-cleaner/main.go
```

### 3. Tentukan Branch Tujuan
Jika branch utama bernama `master`:
```bash
go run cmd/gogit-cleaner/main.go --base master
```

### 4. Paksa Hapus (Force)
Menghapus branch meskipun Git menganggapnya belum sepenuhnya ter-merge (seperti `git branch -D`):
```bash
go run cmd/gogit-cleaner/main.go --force
```

## Opsi CLI

| Flag | Deskripsi | Default |
|------|-----------|---------|
| `--base` | Nama branch tujuan merge (biasanya `main`, `master`, atau `develop`) | `main` |
| `--dry-run` | Hanya menampilkan daftar cabang yang akan dihapus | `false` |
| `--force` | Menggunakan `-D` saat menghapus cabang | `false` |
| `--help` | Menampilkan panduan bantuan | - |
