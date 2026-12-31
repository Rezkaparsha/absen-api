package handlers // Menandakan file ini berada di folder/package "handlers"

import (
	"fmt"      // Dipakai untuk merangkai teks nama file, durasi, dan kunci map
	"net/http" // Dipakai untuk konstanta kode status HTTP (200, 400, 500)
	"strconv"  // Dipakai untuk mengubah parameter query user_id dari string ke angka
	"strings"  // Dipakai untuk merapikan teks, huruf kecil, dan pencocokan status
	"time"     // Dipakai untuk menghitung rentang harian, mingguan, bulanan, dan hari kerja

	"absen-api/config" // Mengakses koneksi database config.DB
	"absen-api/models" // Mengakses struct Absen, User, dan Holiday

	"github.com/gin-gonic/gin"   // Framework Gin untuk membaca query & mengirim JSON / file download
	"github.com/xuri/excelize/v2" // Library pembuat file Excel (.xlsx)
)

// TidakMasukItem mewakili 1 user pada 1 hari kerja (Sen-Jum, bukan libur) yang belum punya absen/izin/sakit
type TidakMasukItem struct {
	UserID  uint   `json:"user_id"` // ID user
	Nama    string `json:"nama"`    // Nama user
	Email   string `json:"email"`   // Email user
	Tanggal string `json:"tanggal"` // Tanggal format YYYY-MM-DD
	Status  string `json:"status"`  // Selalu bernilai "Tidak Masuk"
}

// RingkasanLaporan menampung total rekap angka dari hasil filter admin
type RingkasanLaporan struct {
	TotalData        int    `json:"total_data"`         // Jumlah baris data absen yang tampil
	TotalHadir       int    `json:"total_hadir"`        // Jumlah status Hadir
	TotalTerlambat   int    `json:"total_terlambat"`    // Jumlah status Terlambat
	TotalIzin        int    `json:"total_izin"`         // Jumlah status Izin
	TotalSakit       int    `json:"total_sakit"`        // Jumlah status Sakit
	TotalTidakMasuk  int    `json:"total_tidak_masuk"`  // Jumlah hari kerja tanpa keterangan
	TotalDurasiMenit int    `json:"total_durasi_menit"` // Akumulasi durasi kerja (menit)
	TotalDurasiTeks  string `json:"total_durasi_teks"`  // Akumulasi durasi kerja dalam format jam & menit
}

// HasilLaporanAdmin adalah wadah bersama agar endpoint JSON dan Export Excel memakai query yang persis sama
type HasilLaporanAdmin struct {
	Periode      string           // harian, mingguan, bulanan, kustom, atau semua
	Dari         string           // Tanggal awal rentang (YYYY-MM-DD) atau kosong jika "semua"
	Sampai       string           // Tanggal akhir rentang (YYYY-MM-DD) atau kosong jika "semua"
	StatusFilter string           // Nilai filter status (atau kosong jika semua status)
	NamaFile     string           // Rekomendasi nama file .xlsx saat diunduh
	Data         []models.Absen   // Daftar baris data absensi
	TidakMasuk   []TidakMasukItem // Daftar hari kerja tanpa keterangan (hanya dihitung jika ada rentang tanggal)
	Ringkasan    RingkasanLaporan // Total angka rekap
}

// parseTanggalWIB mengubah teks YYYY-MM-DD menjadi time.Time sesuai zona waktu server
func parseTanggalWIB(tgl string, loc *time.Location) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", tgl, loc)
}

// formatDurasiMenit mengubah angka menit menjadi teks "X jam Y menit"
func formatDurasiMenit(totalMenit int) string {
	jam := totalMenit / 60   // Pembagian bulat untuk jam
	menit := totalMenit % 60 // Sisa bagi untuk menit
	return fmt.Sprintf("%d jam %d menit", jam, menit)
}

// formatJamAbsen mengubah pointer *time.Time menjadi "HH:MM:SS" atau "-" jika nil
func formatJamAbsen(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Format("15:04:05")
}

// tentukanRentangLaporan menerjemahkan query periode/tanggal/dari/sampai menjadi tanggal awal & akhir
func tentukanRentangLaporan(periode, tanggalStr, dariStr, sampaiStr string, now time.Time) (string, string, string, error) {
	loc := now.Location() // Pakai zona waktu lokal server (WIB)

	// Jika admin mengisi rentang kustom ?dari=...&sampai=...
	if dariStr != "" || sampaiStr != "" {
		if dariStr == "" || sampaiStr == "" {
			return "", "", "", fmt.Errorf("Parameter 'dari' dan 'sampai' wajib diisi bersamaan (format YYYY-MM-DD)")
		}
		dariT, err := parseTanggalWIB(dariStr, loc)
		if err != nil {
			return "", "", "", fmt.Errorf("Format tanggal 'dari' tidak valid (gunakan YYYY-MM-DD)")
		}
		sampaiT, err := parseTanggalWIB(sampaiStr, loc)
		if err != nil {
			return "", "", "", fmt.Errorf("Format tanggal 'sampai' tidak valid (gunakan YYYY-MM-DD)")
		}
		if sampaiT.Before(dariT) {
			return "", "", "", fmt.Errorf("Tanggal 'sampai' tidak boleh lebih awal dari tanggal 'dari'")
		}
		return "kustom", dariT.Format("2006-01-02"), sampaiT.Format("2006-01-02"), nil
	}

	// Tentukan tanggal acuan untuk periode harian/mingguan/bulanan (default: hari ini)
	acuan := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if tanggalStr != "" {
		parsed, err := parseTanggalWIB(tanggalStr, loc)
		if err != nil {
			return "", "", "", fmt.Errorf("Format 'tanggal' tidak valid (gunakan YYYY-MM-DD)")
		}
		acuan = parsed
	}

	switch periode {
	case "", "semua": // Tanpa batas rentang tanggal
		return "semua", "", "", nil
	case "harian": // 1 hari sesuai tanggal acuan
		tgl := acuan.Format("2006-01-02")
		return "harian", tgl, tgl, nil
	case "mingguan": // Senin s.d. Minggu pada pekan tanggal acuan
		offset := int(acuan.Weekday()) - int(time.Monday) // Jarak hari dari Senin (Senin=1)
		if offset < 0 {                                   // Jika Minggu (0), mundur 6 hari ke Senin sebelumnya
			offset = 6
		}
		senin := acuan.AddDate(0, 0, -offset)
		minggu := senin.AddDate(0, 0, 6)
		return "mingguan", senin.Format("2006-01-02"), minggu.Format("2006-01-02"), nil
	case "bulanan": // Tanggal 1 s.d. akhir bulan pada bulan tanggal acuan
		awal := time.Date(acuan.Year(), acuan.Month(), 1, 0, 0, 0, 0, loc)
		akhir := awal.AddDate(0, 1, -1) // Mundur 1 hari dari tanggal 1 bulan berikutnya
		return "bulanan", awal.Format("2006-01-02"), akhir.Format("2006-01-02"), nil
	default:
		return "", "", "", fmt.Errorf("Filter 'periode' hanya boleh: harian, mingguan, bulanan, atau semua")
	}
}

// ambilDataLaporanAdmin menjalankan query filter laporan dan menghitung ringkasan + daftar tidak masuk
func ambilDataLaporanAdmin(c *gin.Context) (HasilLaporanAdmin, int, string) {
	now := time.Now()
	loc := now.Location()
	hariIni := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	// 1. Baca semua query filter dari URL
	periodeIn := strings.ToLower(strings.TrimSpace(c.Query("periode")))
	tanggalIn := strings.TrimSpace(c.Query("tanggal"))
	dariIn := strings.TrimSpace(c.Query("dari"))
	sampaiIn := strings.TrimSpace(c.Query("sampai"))
	statusIn := strings.ToLower(strings.TrimSpace(c.Query("status")))
	q := strings.TrimSpace(c.Query("q"))
	userIDStr := strings.TrimSpace(c.Query("user_id"))

	// Validasi filter status yang diperbolehkan
	allowedStatus := map[string]bool{
		"":            true,
		"hadir":       true,
		"terlambat":   true,
		"izin":        true,
		"sakit":       true,
		"tidak_masuk": true,
	}
	if !allowedStatus[statusIn] {
		return HasilLaporanAdmin{}, http.StatusBadRequest, "Filter 'status' hanya boleh: hadir, terlambat, izin, sakit, atau tidak_masuk"
	}

	// Validasi filter user_id jika diisi
	var filterUserID uint
	if userIDStr != "" {
		id64, err := strconv.ParseUint(userIDStr, 10, 64)
		if err != nil || id64 == 0 {
			return HasilLaporanAdmin{}, http.StatusBadRequest, "Filter 'user_id' tidak valid"
		}
		filterUserID = uint(id64)
	}

	// 2. Ubah parameter periode/tanggal menjadi rentang konkret (dari .. sampai)
	periode, dari, sampai, err := tentukanRentangLaporan(periodeIn, tanggalIn, dariIn, sampaiIn, now)
	if err != nil {
		return HasilLaporanAdmin{}, http.StatusBadRequest, err.Error()
	}
	if statusIn == "tidak_masuk" && dari == "" {
		return HasilLaporanAdmin{}, http.StatusBadRequest, "Untuk filter status 'tidak_masuk', wajib pilih periode (harian/mingguan/bulanan) atau rentang dari & sampai"
	}

	// 3. Ambil data absensi (lewati jika admin secara khusus hanya meminta status=tidak_masuk)
	dataAbsen := []models.Absen{}
	if statusIn != "tidak_masuk" {
		query := config.DB.Model(&models.Absen{})
		if dari != "" && sampai != "" {
			query = query.Where("tanggal >= ? AND tanggal <= ?", dari, sampai)
		}
		if filterUserID > 0 {
			query = query.Where("user_id = ?", filterUserID)
		}
		if statusIn != "" {
			// LOWER(status) agar data lama yang tertulis "izin" huruf kecil tetap ikut terjaring
			query = query.Where("LOWER(status) = ?", statusIn)
		}
		if q != "" {
			like := "%" + q + "%"
			query = query.Where("nama LIKE ? OR alasan LIKE ? OR lokasi_kerja LIKE ? OR catatan LIKE ?", like, like, like, like)
		}
		if err := query.Order("tanggal desc, id desc").Find(&dataAbsen).Error; err != nil {
			return HasilLaporanAdmin{}, http.StatusInternalServerError, "Gagal mengambil data laporan absensi"
		}
	}

	// 4. Hitung ringkasan angka dari baris absen yang terjaring
	ringkas := RingkasanLaporan{
		TotalData: len(dataAbsen),
	}
	for _, a := range dataAbsen {
		switch strings.ToLower(strings.TrimSpace(a.Status)) {
		case "hadir":
			ringkas.TotalHadir++
		case "terlambat":
			ringkas.TotalTerlambat++
		case "izin":
			ringkas.TotalIzin++
		case "sakit":
			ringkas.TotalSakit++
		}
		ringkas.TotalDurasiMenit += a.DurasiMenit
	}
	ringkas.TotalDurasiTeks = formatDurasiMenit(ringkas.TotalDurasiMenit)

	// 5. Hitung daftar hari kerja "Tidak Masuk" (hanya jika ada rentang tanggal & status kosong atau tidak_masuk)
	tidakMasuk := []TidakMasukItem{}
	if dari != "" && sampai != "" && (statusIn == "" || statusIn == "tidak_masuk") {
		mulaiCek, _ := parseTanggalWIB(dari, loc)
		akhirCek, _ := parseTanggalWIB(sampai, loc)
		if akhirCek.After(hariIni) { // Tanggal masa depan tidak boleh dianggap "Tidak Masuk"
			akhirCek = hariIni
		}

		if !mulaiCek.After(akhirCek) {
			akhirStr := akhirCek.Format("2006-01-02")

			// Ambil daftar hari libur di rentang tanggal tersebut
			var liburList []models.Holiday
			if err := config.DB.Where("tanggal >= ? AND tanggal <= ?", dari, akhirStr).Find(&liburList).Error; err != nil {
				return HasilLaporanAdmin{}, http.StatusInternalServerError, "Gagal memeriksa data hari libur"
			}
			holidaySet := make(map[string]bool, len(liburList))
			for _, h := range liburList {
				holidaySet[h.Tanggal] = true
			}

			// Ambil user aktif dengan role "user" (admin tidak dihitung sebagai peserta absen PKL)
			userQuery := config.DB.Where("role = ? AND is_active = ?", "user", true)
			if filterUserID > 0 {
				userQuery = userQuery.Where("id = ?", filterUserID)
			}
			if q != "" {
				like := "%" + q + "%"
				userQuery = userQuery.Where("nama LIKE ? OR email LIKE ?", like, like)
			}
			var users []models.User
			if err := userQuery.Order("nama asc").Find(&users).Error; err != nil {
				return HasilLaporanAdmin{}, http.StatusInternalServerError, "Gagal mengambil daftar user aktif"
			}

			// Ambil seluruh absen/izin/sakit pada rentang ini agar pengecekan tidak meleset walau filter status berbeda
			var absenCek []models.Absen
			if err := config.DB.Select("user_id, tanggal").Where("tanggal >= ? AND tanggal <= ?", dari, akhirStr).Find(&absenCek).Error; err != nil {
				return HasilLaporanAdmin{}, http.StatusInternalServerError, "Gagal memeriksa kehadiran pada rentang tanggal"
			}
			sudahAda := make(map[string]bool, len(absenCek))
			for _, a := range absenCek {
				if a.UserID != nil {
					sudahAda[fmt.Sprintf("%d|%s", *a.UserID, a.Tanggal)] = true
				}
			}

			// Cek maksimal 62 hari agar query tetap ringan dan aman
			steps := 0
			for d := mulaiCek; !d.After(akhirCek) && steps < 62; d = d.AddDate(0, 0, 1) {
				steps++
				if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday { // Lewati akhir pekan
					continue
				}
				tgl := d.Format("2006-01-02")
				if holidaySet[tgl] { // Lewati hari libur nasional/kantor
					continue
				}
				for _, u := range users {
					// Lewati tanggal sebelum akun user tersebut dibuat agar user baru tidak dianggap alpa di masa lalu
					if u.CreatedAt.Format("2006-01-02") > tgl {
						continue
					}
					if !sudahAda[fmt.Sprintf("%d|%s", u.ID, tgl)] {
						tidakMasuk = append(tidakMasuk, TidakMasukItem{
							UserID:  u.ID,
							Nama:    u.Nama,
							Email:   u.Email,
							Tanggal: tgl,
							Status:  "Tidak Masuk",
						})
					}
				}
			}
		}
	}
	ringkas.TotalTidakMasuk = len(tidakMasuk)

	// 6. Susun nama file export Excel yang rapi sesuai filter
	namaFile := "laporan_absen_semua.xlsx"
	if dari != "" && sampai != "" {
		if dari == sampai {
			namaFile = fmt.Sprintf("laporan_absen_%s_%s.xlsx", periode, dari)
		} else {
			namaFile = fmt.Sprintf("laporan_absen_%s_%s_sd_%s.xlsx", periode, dari, sampai)
		}
	}

	hasil := HasilLaporanAdmin{
		Periode:      periode,
		Dari:         dari,
		Sampai:       sampai,
		StatusFilter: statusIn,
		NamaFile:     namaFile,
		Data:         dataAbsen,
		TidakMasuk:   tidakMasuk,
		Ringkasan:    ringkas,
	}
	return hasil, http.StatusOK, ""
}

// GetAdminAbsen menampilkan seluruh riwayat absensi dengan filter & ringkasan (GET /admin/absen)
func GetAdminAbsen(c *gin.Context) {
	hasil, statusCode, errMsg := ambilDataLaporanAdmin(c)
	if statusCode != http.StatusOK {
		c.JSON(statusCode, gin.H{"pesan": errMsg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"periode":     hasil.Periode,
		"dari":        hasil.Dari,
		"sampai":      hasil.Sampai,
		"status":      hasil.StatusFilter,
		"ringkasan":   hasil.Ringkasan,
		"data":        hasil.Data,
		"tidak_masuk": hasil.TidakMasuk,
	})
}

// ExportAdminAbsenExcel membuat dan mengirim file .xlsx berdasarkan filter yang sama (GET /admin/absen/export)
func ExportAdminAbsenExcel(c *gin.Context) {
	hasil, statusCode, errMsg := ambilDataLaporanAdmin(c)
	if statusCode != http.StatusOK {
		c.JSON(statusCode, gin.H{"pesan": errMsg})
		return
	}

	// Bentuk base URL server agar kolom Foto Bukti bisa dijadikan tautan (hyperlink) yang langsung terbuka
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	} else if fwd := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")); fwd != "" {
		scheme = fwd
	}
	baseURL := scheme + "://" + c.Request.Host

	// Helper untuk memperkirakan jumlah baris saat teks panjang dibungkus (WrapText)
	estimasiBaris := func(teks string, lebarKolom float64) int {
		if teks == "" || lebarKolom <= 2 {
			return 1
		}
		maksChar := int(lebarKolom) - 2
		total := 0
		for _, seg := range strings.Split(teks, "\n") {
			panjang := len([]rune(seg))
			if panjang == 0 {
				total++
				continue
			}
			total += (panjang + maksChar - 1) / maksChar
		}
		if total < 1 {
			return 1
		}
		return total
	}

	f := excelize.NewFile() // Buat workbook Excel baru di memori
	defer f.Close()         // Pastikan sumber daya memori file selalu dibersihkan

	// === SHEET 1: Data Absensi ===
	sheetData := "Data Absensi"
	if err := f.SetSheetName("Sheet1", sheetData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyiapkan sheet Excel"})
		return
	}

	// Garis tepi tipis untuk seluruh sel tabel agar rapi saat dicetak/dibuka
	borderTipis := []excelize.Border{
		{Type: "left", Color: "D1D5DB", Style: 1},
		{Type: "right", Color: "D1D5DB", Style: 1},
		{Type: "top", Color: "D1D5DB", Style: 1},
		{Type: "bottom", Color: "D1D5DB", Style: 1},
	}

	// Gaya tampilan judul, subjudul, header, isi, dan tautan foto
	styleTitle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 14, Color: "111827"},
	})
	styleSub, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "4B5563"},
	})
	styleHeader, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1F2937"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    borderTipis,
	})
	styleData, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "top", WrapText: true},
		Border:    borderTipis,
	})
	styleDataCenter, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "top", WrapText: true},
		Border:    borderTipis,
	})
	styleLink, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Color: "2563EB", Underline: "single"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "top", WrapText: true},
		Border:    borderTipis,
	})

	// Judul & keterangan filter di bagian atas
	_ = f.MergeCell(sheetData, "A1", "L1")
	_ = f.SetCellValue(sheetData, "A1", "LAPORAN ABSENSI PKL")
	_ = f.SetCellStyle(sheetData, "A1", "L1", styleTitle)

	rentangTeks := "Semua Tanggal"
	if hasil.Dari != "" && hasil.Sampai != "" {
		rentangTeks = hasil.Dari + " s.d. " + hasil.Sampai
	}
	statusTeks := "Semua Status"
	if hasil.StatusFilter != "" {
		statusTeks = hasil.StatusFilter
	}
	_ = f.MergeCell(sheetData, "A2", "L2")
	_ = f.SetCellValue(sheetData, "A2", fmt.Sprintf("Periode: %s | Rentang: %s | Status: %s | Dicetak: %s", hasil.Periode, rentangTeks, statusTeks, time.Now().Format("2006-01-02 15:04")))
	_ = f.SetCellStyle(sheetData, "A2", "L2", styleSub)

	// Baris header tabel (baris ke-4)
	headers := []string{"No", "Tanggal", "Nama", "Status", "Clock In", "Clock Out", "Durasi", "Terlambat", "Lokasi Kerja", "Alasan", "Catatan", "Foto Bukti"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 4)
		_ = f.SetCellValue(sheetData, cell, h)
	}
	_ = f.SetCellStyle(sheetData, "A4", "L4", styleHeader)
	_ = f.SetRowHeight(sheetData, 4, 24)

	// Atur lebar kolom agar teks dan tautan foto lega saat dibuka
	lebarKolom := map[string]float64{
		"A": 6, "B": 14, "C": 22, "D": 14, "E": 11, "F": 11,
		"G": 17, "H": 11, "I": 20, "J": 30, "K": 38, "L": 46,
	}
	for kol, lebar := range lebarKolom {
		_ = f.SetColWidth(sheetData, kol, kol, lebar)
	}

	// Isi baris data absensi mulai dari baris ke-5
	if len(hasil.Data) == 0 {
		_ = f.MergeCell(sheetData, "A5", "L5")
		_ = f.SetCellValue(sheetData, "A5", "Tidak ada data absensi pada filter ini.")
		_ = f.SetCellStyle(sheetData, "A5", "L5", styleDataCenter)
		_ = f.SetRowHeight(sheetData, 5, 22)
	} else {
		for idx, a := range hasil.Data {
			row := 5 + idx
			telatTeks := "Tidak"
			if a.Terlambat {
				telatTeks = "Ya"
			}

			// Seragamkan pemisah folder "\" (data lama Windows) menjadi "/" dan rapikan spasi
			fotoPath := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(a.FotoBukti), "\\", "/"), "/")
			tampilFoto := "-"
			if fotoPath != "" {
				tampilFoto = fotoPath
			}

			nilai := []interface{}{
				idx + 1,
				a.Tanggal,
				a.Nama,
				a.Status,
				formatJamAbsen(a.ClockIn),
				formatJamAbsen(a.ClockOut),
				a.DurasiTeks,
				telatTeks,
				a.LokasiKerja,
				a.Alasan,
				a.Catatan,
				tampilFoto,
			}
			for colIdx, v := range nilai {
				cell, _ := excelize.CoordinatesToCellName(colIdx+1, row)
				_ = f.SetCellValue(sheetData, cell, v)
				switch colIdx {
				case 0, 1, 3, 4, 5, 6, 7: // Kolom angka/kode/jam diratakan tengah
					_ = f.SetCellStyle(sheetData, cell, cell, styleDataCenter)
				case 11: // Kolom Foto Bukti (L)
					if fotoPath != "" {
						_ = f.SetCellHyperLink(sheetData, cell, baseURL+"/"+fotoPath, "External")
						_ = f.SetCellStyle(sheetData, cell, cell, styleLink)
					} else {
						_ = f.SetCellStyle(sheetData, cell, cell, styleDataCenter)
					}
				default: // Kolom teks (Nama, Lokasi, Alasan, Catatan) rata kiri + WrapText
					_ = f.SetCellStyle(sheetData, cell, cell, styleData)
				}
			}

			// Sesuaikan tinggi baris agar teks panjang (Alasan/Catatan/Foto) tidak terpotong
			maxBaris := 1
			for _, cek := range []struct {
				teks  string
				lebar float64
			}{
				{a.Nama, lebarKolom["C"]},
				{a.LokasiKerja, lebarKolom["I"]},
				{a.Alasan, lebarKolom["J"]},
				{a.Catatan, lebarKolom["K"]},
				{tampilFoto, lebarKolom["L"]},
			} {
				if b := estimasiBaris(cek.teks, cek.lebar); b > maxBaris {
					maxBaris = b
				}
			}
			tinggi := 20.0
			if maxBaris > 1 {
				tinggi = float64(maxBaris)*16.0 + 6.0
			}
			_ = f.SetRowHeight(sheetData, row, tinggi)
		}
	}

	// === SHEET 2: Ringkasan & Daftar Tidak Masuk ===
	sheetRingkas := "Ringkasan"
	if _, err := f.NewSheet(sheetRingkas); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat sheet ringkasan Excel"})
		return
	}

	_ = f.MergeCell(sheetRingkas, "A1", "E1")
	_ = f.SetCellValue(sheetRingkas, "A1", "RINGKASAN LAPORAN ABSENSI")
	_ = f.SetCellStyle(sheetRingkas, "A1", "E1", styleTitle)

	_ = f.SetCellValue(sheetRingkas, "A3", "Keterangan")
	_ = f.SetCellValue(sheetRingkas, "B3", "Jumlah")
	_ = f.SetCellStyle(sheetRingkas, "A3", "B3", styleHeader)
	_ = f.SetRowHeight(sheetRingkas, 3, 22)

	rekapRows := [][]interface{}{
		{"Total Data Absensi", hasil.Ringkasan.TotalData},
		{"Hadir", hasil.Ringkasan.TotalHadir},
		{"Terlambat", hasil.Ringkasan.TotalTerlambat},
		{"Izin", hasil.Ringkasan.TotalIzin},
		{"Sakit", hasil.Ringkasan.TotalSakit},
		{"Tidak Masuk (Tanpa Keterangan)", hasil.Ringkasan.TotalTidakMasuk},
		{"Total Durasi Kerja", hasil.Ringkasan.TotalDurasiTeks},
	}
	for i, rr := range rekapRows {
		row := 4 + i
		cellA := fmt.Sprintf("A%d", row)
		cellB := fmt.Sprintf("B%d", row)
		_ = f.SetCellValue(sheetRingkas, cellA, rr[0])
		_ = f.SetCellValue(sheetRingkas, cellB, rr[1])
		_ = f.SetCellStyle(sheetRingkas, cellA, cellA, styleData)
		_ = f.SetCellStyle(sheetRingkas, cellB, cellB, styleDataCenter)
	}

	// Tabel daftar tidak masuk mulai baris ke-13
	_ = f.MergeCell(sheetRingkas, "A12", "E12")
	_ = f.SetCellValue(sheetRingkas, "A12", "DAFTAR HARI KERJA TANPA KETERANGAN (TIDAK MASUK)")
	_ = f.SetCellStyle(sheetRingkas, "A12", "E12", styleTitle)

	tmHeaders := []string{"No", "Tanggal", "Nama", "Email", "Status"}
	for i, h := range tmHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 13)
		_ = f.SetCellValue(sheetRingkas, cell, h)
	}
	_ = f.SetCellStyle(sheetRingkas, "A13", "E13", styleHeader)
	_ = f.SetRowHeight(sheetRingkas, 13, 22)

	if len(hasil.TidakMasuk) == 0 {
		_ = f.MergeCell(sheetRingkas, "A14", "E14")
		pesanTM := "Tidak ada user tanpa keterangan pada rentang ini."
		if hasil.Periode == "semua" {
			pesanTM = "Pilih periode harian/mingguan/bulanan atau rentang dari & sampai untuk menghitung Tidak Masuk."
		}
		_ = f.SetCellValue(sheetRingkas, "A14", pesanTM)
		_ = f.SetCellStyle(sheetRingkas, "A14", "E14", styleData)
		_ = f.SetRowHeight(sheetRingkas, 14, 24)
	} else {
		for idx, item := range hasil.TidakMasuk {
			row := 14 + idx
			_ = f.SetCellValue(sheetRingkas, fmt.Sprintf("A%d", row), idx+1)
			_ = f.SetCellValue(sheetRingkas, fmt.Sprintf("B%d", row), item.Tanggal)
			_ = f.SetCellValue(sheetRingkas, fmt.Sprintf("C%d", row), item.Nama)
			_ = f.SetCellValue(sheetRingkas, fmt.Sprintf("D%d", row), item.Email)
			_ = f.SetCellValue(sheetRingkas, fmt.Sprintf("E%d", row), item.Status)
			_ = f.SetCellStyle(sheetRingkas, fmt.Sprintf("A%d", row), fmt.Sprintf("B%d", row), styleDataCenter)
			_ = f.SetCellStyle(sheetRingkas, fmt.Sprintf("C%d", row), fmt.Sprintf("D%d", row), styleData)
			_ = f.SetCellStyle(sheetRingkas, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), styleDataCenter)
		}
	}

	_ = f.SetColWidth(sheetRingkas, "A", "A", 32)
	_ = f.SetColWidth(sheetRingkas, "B", "B", 20)
	_ = f.SetColWidth(sheetRingkas, "C", "C", 22)
	_ = f.SetColWidth(sheetRingkas, "D", "D", 28)
	_ = f.SetColWidth(sheetRingkas, "E", "E", 16)

	// Ubah file Excel menjadi byte buffer lalu kirim sebagai lampiran unduhan
	buf, err := f.WriteToBuffer()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat file Excel"})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", hasil.NamaFile))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}