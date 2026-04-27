# KimiaFarma Domain Screen

Project Go untuk melakukan screening domain yang mengandung kata **`kimiafarma`**, kemudian memeriksa apakah domain tersebut:

- dapat di-resolve melalui DNS,
- dapat diakses melalui HTTP/HTTPS,
- memiliki halaman aktif,
- redirect/parked,
- tidak memiliki halaman,
- atau perlu di-skip karena kondisi tertentu.

Project ini dibuat sebagai pembelajaran **learning by doing** untuk tugas basic **Security Engineer**.

---

## Tujuan Project

Tujuan utama project ini adalah membantu proses screening domain yang mengandung keyword **`kimiafarma`** dengan alur berikut:

1. mengambil kandidat domain dari sumber online publik atau file lokal,
2. menormalisasi domain,
3. menghapus duplikat,
4. melakukan DNS checking,
5. melakukan HTTP/HTTPS probing,
6. mengklasifikasikan hasil,
7. menyimpan hasil ke file CSV dan JSON.

---

## Fitur

- Pencarian kandidat domain dari **RapidDNS** (mode online)
- Fallback input dari file TXT
- Filtering domain berdasarkan keyword
- Normalisasi domain
- Deduplication
- DNS resolution check
- Klasifikasi IP DNS:
  - public
  - suspicious (loopback/private/special-use)
  - unresolved
- HTTP/HTTPS probing
- Klasifikasi hasil web:
  - `ada_page`
  - `tidak_ada_page`
  - `redirected_or_parked`
  - `redirected_external`
  - `blocked_or_challenge_page`
  - `dns_unresolved`
  - `dns_suspicious_skipped`
- Export hasil ke:
  - CSV
  - JSON
  - file CSV terpisah per kategori

---

## Struktur Project

```text
kimiafarma-domain-screen/
├── cmd/
│   └── scanner/
├── data/
├── internal/
│   ├── analyze/
│   ├── classify/
│   ├── dnscheck/
│   ├── input/
│   ├── normalize/
│   ├── output/
│   └── probe/
├── pkg/
│   └── model/
└── results/
```

### Penjelasan Folder

- `cmd/scanner`  
  Entry point aplikasi.

- `data`  
  Tempat file input manual / raw domain list.

- `internal/input`  
  Logic untuk membaca input dari file dan mengambil kandidat domain dari source online.

- `internal/normalize`  
  Normalisasi domain agar format konsisten.

- `internal/dnscheck`  
  Cek apakah domain resolve dan klasifikasi jenis IP hasil DNS.

- `internal/probe`  
  HTTP/HTTPS probing.

- `internal/classify`  
  Logic klasifikasi hasil web.

- `internal/output`  
  Menyimpan hasil ke CSV/JSON dan memfilter hasil per kategori.

- `pkg/model`  
  Struct model hasil scan.

- `results`  
  Output hasil screening.

---

## Alur Kerja

```text
Source online / file
        ↓
Filter keyword kimiafarma
        ↓
Normalize domain
        ↓
Remove duplicates
        ↓
DNS check
        ↓
HTTP/HTTPS probe
        ↓
Classification
        ↓
Write results to CSV/JSON
```

---

## Source Input

Project ini mendukung 3 mode input:

### 1. `file`
Mengambil kandidat domain dari file lokal.

### 2. `rapiddns`
Mengambil kandidat domain dari sumber online publik RapidDNS.

### 3. `both`
Menggabungkan hasil dari file lokal dan RapidDNS.

> Catatan: hasil dari RapidDNS guest/public source bersifat **source-dependent** dan **tidak menjamin enumerasi lengkap seluruh domain di internet**.

---

## Klasifikasi Hasil

### Klasifikasi DNS

- `resolved`  
  Domain berhasil resolve ke public IP.

- `suspicious`  
  Domain resolve ke loopback/private/special-use IP.

- `unresolved`  
  Domain tidak berhasil resolve.

### Klasifikasi Final

- `ada_page`  
  Domain memiliki halaman aktif.

- `tidak_ada_page`  
  Domain resolve, tetapi tidak memberikan halaman yang dapat diakses.

- `redirected_or_parked`  
  Domain redirect ke provider parked/broker/domain sales.

- `redirected_external`  
  Domain redirect ke host eksternal lain.

- `blocked_or_challenge_page`  
  Halaman terproteksi challenge/anti-bot.

- `dns_unresolved`  
  Domain tidak di-probe karena unresolved.

- `dns_suspicious_skipped`  
  Domain tidak di-probe karena hasil DNS suspicious.

---

## Cara Menjalankan

### 1. Inisialisasi module

```bash
go mod tidy
```

### 2. Jalankan mode online (RapidDNS)

```bash
go run ./cmd/scanner -source rapiddns -keyword kimiafarma
```

### 3. Jalankan mode file

```bash
go run ./cmd/scanner -source file -input data/raw_domains.txt -keyword kimiafarma
```

### 4. Jalankan mode gabungan

```bash
go run ./cmd/scanner -source both -input data/raw_domains.txt -keyword kimiafarma
```

### 5. Batasi jumlah halaman RapidDNS

```bash
go run ./cmd/scanner -source rapiddns -keyword kimiafarma -rapiddns-pages 2
```

### 6. Probe domain suspicious juga

```bash
go run ./cmd/scanner -source rapiddns -keyword kimiafarma -probe-suspicious
```

---

## Output Hasil

Semua hasil akan disimpan di folder `results/`.

### File utama

- `scan_results.csv`
- `scan_results.json`

### File kategori

- `ada_page.csv`
- `tidak_ada_page.csv`
- `redirected_or_parked.csv`
- `redirected_external.csv`
- `skipped.csv`

---

## Contoh Output Ringkas

Contoh interpretasi hasil:

- `kimiafarma.co.id` → `ada_page`
- `kimiafarma.app` → `ada_page`
- `kimiafarma.com` → `redirected_or_parked`
- `mail.kimiafarma.app` → `tidak_ada_page`
- `kimiafarma.site` → `dns_unresolved`

---

## Contoh Kolom CSV

- `domain`
- `source`
- `ips`
- `dns_status`
- `dns_note`
- `probe_status`
- `final_classification`
- `skipped_reason`
- `attempted_url`
- `final_url`
- `status_code`
- `title`
- `content_type`
- `has_page`
- `error_string`

---

## Catatan Teknis

- HTTPS diprioritaskan terlebih dahulu.
- Jika HTTPS gagal, program akan mencoba HTTP.
- Domain unresolved tidak akan diprobe.
- Domain suspicious tidak diprobe secara default.
- `has_page = true` hanya untuk klasifikasi `ada_page`.
- Redirect/parked tetap dicatat, tetapi tidak dianggap sebagai halaman aktif target.

---

## Keterbatasan

- RapidDNS guest/public source memiliki keterbatasan hasil dan coverage.
- Enumerasi source online tidak menjamin hasil lengkap 100%.
- Beberapa domain dapat berubah status sewaktu-waktu.
- Beberapa hasil DNS dapat bersifat sementara tergantung resolver/jaringan.
- Timeout probing dapat dipengaruhi kondisi jaringan lokal.

---

## Pengembangan Selanjutnya

Beberapa pengembangan yang bisa dilakukan:

- menambahkan concurrency untuk mempercepat probing,
- menambahkan retry policy untuk HTTP probing,
- menambahkan multi-source input online,
- menambahkan export Excel,
- menambahkan flag untuk only-resolved / only-page,
- menambahkan summary report otomatis.

---

## Ringkasan untuk Supervisor

Project ini dibuat untuk melakukan screening domain yang mengandung keyword **`kimiafarma`** dari sumber publik online maupun file lokal. Domain yang ditemukan kemudian dinormalisasi, dicek DNS, diprobe menggunakan HTTP/HTTPS, lalu diklasifikasikan menjadi domain yang memiliki halaman aktif, redirect/parked, tidak memiliki halaman, atau tidak dapat di-resolve.

Dengan pendekatan ini, proses screening menjadi lebih terstruktur, repeatable, dan hasilnya dapat disimpan dalam format CSV/JSON untuk dokumentasi maupun analisis lanjutan.

---

## Author

Project pembelajaran Security Engineer — learning by doing.

