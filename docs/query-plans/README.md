# Benchmark Query Plan

## 1. Sumber Dataset

Dataset benchmark dibentuk dari gabungan dua dataset berita:

| Sumber | Bahasa | Jumlah Artikel |
|---|---|---:|
| [esteler-ai/idn-news-az](https://huggingface.co/datasets/esteler-ai/idn-news-az) | Indonesia | 1.029.485 |
| [vblagoje/cc_news](https://huggingface.co/datasets/vblagoje/cc_news) | Inggris | 707.910 |
| **Total** | **Indonesia dan Inggris** | **1.737.395** |

## 2. Proses Pengolahan Dataset

Kedua dataset melalui proses pengolahan sebelum digabungkan:

- Dataset berita Indonesia dideduplikasi berdasarkan URL sumber.
- Dataset berita Inggris difilter untuk menghapus artikel dengan judul kosong.
- Kedua dataset digabungkan dan diacak menggunakan seed `42`.
- Setiap artikel diberikan author sintetis untuk membentuk distribusi data yang digunakan dalam pengujian.

Nama author sintetis bukan nama penulis asli artikel.

## 3. Distribusi Author

Dataset menggunakan distribusi author yang tidak merata (*skewed distribution*) untuk merepresentasikan karakteristik beban data yang disebutkan dalam assessment.

Distribusi tersebut terdiri dari:

| Kelompok Author | Jumlah Author | Jumlah Artikel | Persentase |
|---|---:|---:|---:|
| News Desk | 1 | 521.219 | 30,00% |
| Long-tail authors | 20.000 | 1.216.176 | 70,00% |
| **Total** | **20.001** | **1.737.395** | **100%** |

Author `News Desk` memiliki sekitar 30% dari keseluruhan artikel. Sementara itu, 20.000 author lainnya memiliki distribusi antara 1 hingga 99 artikel per author.

Nama author juga tidak bersifat unik. Dataset memiliki 401 nama author berbeda, sehingga satu nama dapat merujuk ke beberapa author ID. Karakteristik ini digunakan untuk menguji pencarian berdasarkan nama author yang memiliki lebih dari satu kecocokan.

## 4. Hasil Dataset

Dataset akhir memiliki jumlah data sebagai berikut:

| Tabel | Jumlah Baris |
|---|---:|
| `articles_kd7` | 1.737.395 |
| `authors` | 20.001 |

Jumlah tersebut merupakan data asli dari hasil pengolahan CSV. Data dummy tambahan untuk kebutuhan integration test tidak termasuk dalam perhitungan.

**File dataset:** [Google Drive – Dataset](https://drive.google.com/drive/folders/147AMbTEixyQiL_g7LoVdglyqTqgnKBZt?usp=sharing)

## 5. Spesifikasi Mesin

| Komponen | Spesifikasi |
|---|---|
| Sistem Operasi | Artix Linux x86_64 |
| Kernel | Linux 6.18.64-1-lts |
| Prosesor | Intel Core i5-10300H (4 core, 8 thread) |
| RAM | 16 GB |
| Penyimpanan | WDC PC SN530 NVMe SSD (476,9 GB) |
| PostgreSQL | 18.7 |
| Arsitektur | x86_64 |

## 6. Metode Benchmark

Query plan dikumpulkan menggunakan PostgreSQL:

`EXPLAIN (ANALYZE, BUFFERS)`

Hasil pengujian disimpan dalam format teks agar execution plan dapat diperiksa secara langsung.