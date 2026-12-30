package handlers // Menandakan file ini berada di folder/package "handlers"

import (
	"errors"   // Dipakai untuk mengecek jenis error database lewat errors.Is(...)
	"io"       // Dipakai untuk membaca isi respons HTTP secara aman dengan batas ukuran (LimitReader)
	"net/http" // Dipakai untuk mengambil file .ics dari internet dan konstanta kode status HTTP
	"os"       // Dipakai untuk membaca alamat HOLIDAY_FEED_URL dari file .env
	"sort"     // Dipakai untuk mengurutkan tanggal libur dari Januari ke Desember
	"strconv"  // Dipakai untuk mengubah query "?tahun=2026" dari string menjadi int
	"strings"  // Dipakai untuk merapikan, memotong, dan memproses teks isi file .ics
	"time"     // Dipakai untuk timeout HTTP, tahun berjalan, dan parsing format tanggal YYYYMMDD

	"absen-api/config" // Mengakses koneksi database config.DB
	"absen-api/models" // Mengakses cetakan struct Holiday

	"github.com/gin-gonic/gin" // Framework Gin untuk membaca request & mengirim response JSON
	"gorm.io/gorm"             // Dipakai untuk konstanta gorm.ErrRecordNotFound
)

// unfoldICSLines menyambungkan baris panjang pada file .ics yang dipecah ke baris berikutnya (standar RFC 5545)
// Dalam format .ics, baris lanjutan selalu diawali 1 spasi (" ") atau tab ("\t")
func unfoldICSLines(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")     // Samakan akhiran baris Windows (\r\n) menjadi \n
	normalized = strings.ReplaceAll(normalized, "\r", "\n") // Samakan akhiran baris Mac lama (\r) menjadi \n
	rawLines := strings.Split(normalized, "\n")             // Pecah teks utuh menjadi potongan per baris

	var lines []string              // Wadah hasil baris yang sudah rapi
	for _, line := range rawLines { // Periksa setiap baris satu per satu
		// Jika baris diawali spasi/tab dan sudah ada baris sebelumnya, berarti ini sambungan baris sebelumnya
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(lines) > 0 {
			lines[len(lines)-1] += line[1:] // Tempelkan teks (tanpa spasi/tab penanda awal) ke baris sebelumnya
			continue                        // Lanjut ke baris berikutnya
		}
		lines = append(lines, line) // Baris baru yang berdiri sendiri, masukkan ke slice lines
	}
	return lines // Kembalikan daftar baris .ics yang sudah utuh
}

// unescapeICSText mengembalikan karakter yang di-escape di dalam SUMMARY .ics (misal \, jadi ,)
func unescapeICSText(s string) string {
	var b strings.Builder       // Penampung teks hasil yang hemat memori
	for i := 0; i < len(s); i++ { // Telusuri setiap byte teks (aman untuk UTF-8 karena escape hanya ASCII)
		if s[i] == '\\' && i+1 < len(s) { // Jika menemukan backslash "\" dan masih ada karakter sesudahnya
			i++ // Lompat ke karakter setelah "\"
			switch s[i] {
			case 'n', 'N': // "\n" atau "\N" berarti baris baru
				b.WriteByte(' ') // Ganti menjadi spasi agar nama libur tetap satu baris rapi
			default: // "\,", "\;", "\\" atau lainnya
				b.WriteByte(s[i]) // Tulis karakter aslinya tanpa backslash
			}
			continue // Lanjut ke iterasi berikutnya
		}
		b.WriteByte(s[i]) // Karakter biasa, langsung salin apa adanya
	}
	return strings.TrimSpace(b.String()) // Kembalikan teks yang sudah dibersihkan spasi pinggirnya
}

// parseICSDate mengambil tanggal dari baris DTSTART atau DTEND (contoh: "DTSTART;VALUE=DATE:20260101")
func parseICSDate(line string) (time.Time, bool) {
	idx := strings.Index(line, ":")      // Cari posisi tanda ":" pertama yang memisahkan nama properti dan nilainya
	if idx == -1 || idx+1 >= len(line) { // Tolak jika tidak ada ":" atau nilainya kosong
		return time.Time{}, false
	}
	val := strings.TrimSpace(line[idx+1:]) // Ambil bagian nilai setelah ":"
	if len(val) < 8 {                      // Tanggal minimal punya 8 karakter (YYYYMMDD)
		return time.Time{}, false
	}
	t, err := time.Parse("20060102", val[:8]) // Ubah 8 karakter pertama (YYYYMMDD) menjadi tipe time.Time
	if err != nil {                           // Jika gagal diubah menjadi tanggal sah
		return time.Time{}, false
	}
	return t, true // Kembalikan tanggal dan tanda berhasil
}

// potongTeks membatasi panjang keterangan agar tidak melebihi batas kolom VARCHAR di MySQL
func potongTeks(teks string, maksRune int) string {
	r := []rune(teks)       // Ubah ke slice rune agar pemotongan aman untuk karakter khusus/UTF-8
	if len(r) <= maksRune { // Belum melewati batas, kembalikan utuh
		return teks
	}
	return strings.TrimSpace(string(r[:maksRune])) // Potong sesuai batas maksimal karakter
}

// parseHolidaysFromICS membaca seluruh VEVENT di file .ics dan mengembalikan map[tanggal]keterangan untuk tahun tertentu
func parseHolidaysFromICS(raw string, tahun int) map[string]string {
	lines := unfoldICSLines(raw)     // Gabungkan dulu baris-baris lanjutan RFC 5545
	hasil := make(map[string]string) // Wadah unik: key = "YYYY-MM-DD", value = keterangan libur

	inEvent := false        // Penanda apakah pembaca sedang berada di dalam blok BEGIN:VEVENT ... END:VEVENT
	var summary string      // Menyimpan nama hari libur (SUMMARY)
	var startDate time.Time // Menyimpan tanggal mulai (DTSTART)
	var endDate time.Time   // Menyimpan tanggal selesai (DTEND, eksklusif untuk all-day event)
	hasStart := false       // Penanda apakah DTSTART valid sudah ditemukan
	hasEnd := false         // Penanda apakah DTEND valid sudah ditemukan

	for _, line := range lines { // Periksa setiap baris .ics
		upper := strings.ToUpper(strings.TrimSpace(line)) // Versi huruf besar untuk pencocokan kata kunci

		if upper == "BEGIN:VEVENT" { // Awal 1 jadwal libur
			inEvent = true          // Masuk ke mode pembacaan event
			summary = ""            // Kosongkan data event sebelumnya
			startDate = time.Time{} // Reset tanggal mulai
			endDate = time.Time{}   // Reset tanggal selesai
			hasStart = false        // Reset penanda DTSTART
			hasEnd = false          // Reset penanda DTEND
			continue                // Lanjut ke baris berikutnya
		}

		if upper == "END:VEVENT" { // Akhir 1 jadwal libur — saatnya menyimpan ke map hasil
			if inEvent && hasStart && summary != "" { // Hanya proses jika punya tanggal mulai dan nama libur
				ket := potongTeks(unescapeICSText(summary), 100) // Rapikan escape & batasi maks 100 karakter

				// Jika ada DTEND > DTSTART (event multi-hari), simpan tiap tanggalnya (maks 31 hari sebagai pengaman)
				if hasEnd && endDate.After(startDate) {
					steps := 0 // Penghitung keamanan agar loop tidak berjalan terlalu panjang
					for d := startDate; d.Before(endDate) && steps < 31; d = d.AddDate(0, 0, 1) {
						steps++                 // Tambah penghitung hari
						if d.Year() != tahun {  // Lewati tanggal di luar tahun yang diminta
							continue
						}
						tgl := d.Format("2006-01-02") // Ubah ke format standar "YYYY-MM-DD"
						if lama, ada := hasil[tgl]; ada && !strings.Contains(lama, ket) {
							hasil[tgl] = potongTeks(lama+" / "+ket, 100) // Gabungkan jika ada 2 acara di tanggal sama
						} else if !ada {
							hasil[tgl] = ket // Simpan keterangan libur untuk tanggal tersebut
						}
					}
				} else if startDate.Year() == tahun { // Event 1 hari biasa (hanya ambil yang sesuai tahun diminta)
					tgl := startDate.Format("2006-01-02") // Format menjadi "YYYY-MM-DD"
					if lama, ada := hasil[tgl]; ada && !strings.Contains(lama, ket) {
						hasil[tgl] = potongTeks(lama+" / "+ket, 100) // Gabungkan jika tanggal sudah ada acara lain
					} else if !ada {
						hasil[tgl] = ket // Simpan keterangan libur
					}
				}
			}
			inEvent = false // Keluar dari blok VEVENT
			continue
		}

		if !inEvent { // Abaikan metadata kalender di luar blok BEGIN:VEVENT
			continue
		}

		// Ambil DTSTART, DTEND, atau SUMMARY (pakai ":" atau ";" agar tidak salah cocok dengan DTSTAMP)
		if strings.HasPrefix(upper, "DTSTART:") || strings.HasPrefix(upper, "DTSTART;") {
			if t, ok := parseICSDate(line); ok { // Jika tanggal mulai berhasil dibaca
				startDate = t
				hasStart = true
			}
		} else if strings.HasPrefix(upper, "DTEND:") || strings.HasPrefix(upper, "DTEND;") {
			if t, ok := parseICSDate(line); ok { // Jika tanggal selesai berhasil dibaca
				endDate = t
				hasEnd = true
			}
		} else if strings.HasPrefix(upper, "SUMMARY:") || strings.HasPrefix(upper, "SUMMARY;") {
			if idx := strings.Index(line, ":"); idx != -1 {
				summary = line[idx+1:] // Simpan isi teks setelah tanda ":" pertama
			}
		}
	}

	return hasil // Kembalikan map tanggal merah untuk tahun yang diminta
}

// SyncHolidays menarik jadwal hari libur dari HOLIDAY_FEED_URL (.ics) dan menyimpannya ke tabel holidays (POST /holidays/sync)
// Query opsional: ?tahun=2026 (jika tidak diisi, otomatis memakai tahun berjalan)
func SyncHolidays(c *gin.Context) {
	// 1. Ambil URL feed .ics dari file .env
	feedURL := strings.TrimSpace(os.Getenv("HOLIDAY_FEED_URL")) // Baca nilai HOLIDAY_FEED_URL dan buang spasi
	if feedURL == "" {                                          // Jika variabel belum diisi di .env
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "HOLIDAY_FEED_URL belum diisi di file .env"}) // Kirim error 400
		return
	}
	if !strings.HasPrefix(feedURL, "https://") && !strings.HasPrefix(feedURL, "http://") { // Pastikan berupa URL HTTP/HTTPS
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format HOLIDAY_FEED_URL tidak valid (wajib diawali https:// atau http://)"}) // Kirim error 400
		return
	}

	// 2. Tentukan tahun yang akan disinkronkan (default: tahun saat ini)
	tahun := time.Now().Year()                                   // Ambil tahun berjalan dari jam server
	if tahunStr := strings.TrimSpace(c.Query("tahun")); tahunStr != "" { // Jika admin mengirim query ?tahun=...
		parsed, err := strconv.Atoi(tahunStr) // Ubah teks tahun menjadi angka bulat
		if err != nil || parsed < 2000 || parsed > 2100 {
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Parameter tahun tidak valid (contoh: ?tahun=2026 atau ?tahun=2027)"}) // Kirim error 400
			return
		}
		tahun = parsed // Pakai tahun yang diminta admin
	}

	// 3. Unduh file .ics dari server eksternal dengan batas waktu 15 detik agar server tidak macet
	client := &http.Client{Timeout: 15 * time.Second} // Buat HTTP client dengan timeout 15 detik
	resp, err := client.Get(feedURL)                  // Kirim GET request ke HOLIDAY_FEED_URL
	if err != nil {                                   // Jika gagal terhubung ke internet / URL error
		c.JSON(http.StatusBadGateway, gin.H{"pesan": "Gagal mengunduh feed hari libur (periksa koneksi internet atau URL .ics)"}) // Kirim error 502
		return
	}
	defer resp.Body.Close() // Wajib tutup koneksi respons setelah fungsi selesai

	if resp.StatusCode != http.StatusOK { // Pastikan server sumber menjawab 200 OK
		c.JSON(http.StatusBadGateway, gin.H{"pesan": "Feed hari libur mengembalikan status HTTP tidak normal", "status_sumber": resp.StatusCode}) // Kirim error 502
		return
	}

	// Batasi pembacaan maksimal 5 MB agar aman dari file tak terduga yang terlalu besar
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20)) // 5<<20 = 5 * 1024 * 1024 byte
	if err != nil {                                                // Jika gagal membaca isi respons
		c.JSON(http.StatusBadGateway, gin.H{"pesan": "Gagal membaca isi file feed hari libur"}) // Kirim error 502
		return
	}
	rawICS := string(bodyBytes) // Ubah byte hasil unduhan menjadi teks string

	if !strings.Contains(strings.ToUpper(rawICS), "BEGIN:VCALENDAR") { // Pastikan file benar-benar berformat iCalendar (.ics)
		c.JSON(http.StatusBadGateway, gin.H{"pesan": "Isi URL bukan format iCalendar (.ics) yang valid"}) // Kirim error 502
		return
	}

	// 4. Ubah teks .ics menjadi daftar tanggal merah untuk tahun terpilih lalu urutkan secara kronologis
	hasilMap := parseHolidaysFromICS(rawICS, tahun)  // Parse teks .ics menjadi map tanggal -> keterangan
	daftarTanggal := make([]string, 0, len(hasilMap)) // Slice kosong untuk menampung kunci tanggal
	for tgl := range hasilMap {                       // Salin setiap tanggal dari map ke slice
		daftarTanggal = append(daftarTanggal, tgl)
	}
	sort.Strings(daftarTanggal) // Urutkan dari tanggal paling awal ke paling akhir (YYYY-MM-DD urut abjad == urut waktu)

	// 5. Simpan ke tabel holidays; lewati tanggal yang sudah ada agar libur manual kantor tidak tertimpa
	ditambahkan := []models.Holiday{} // Inisialisasi slice kosong agar JSON mengembalikan [] (bukan null)
	dilewati := []string{}            // Mencatat tanggal yang sudah ada di DB dan sengaja tidak ditimpa

	for _, tgl := range daftarTanggal { // Loop setiap tanggal libur hasil parse
		var existing models.Holiday                                       // Wadah pengecekan tanggal di database
		err := config.DB.Where("tanggal = ?", tgl).First(&existing).Error // Cari apakah tanggal ini sudah ada
		if err == nil {                                                   // Tanggal sudah ada (entah hasil sync sebelumnya atau libur manual admin)
			dilewati = append(dilewati, tgl+" ("+existing.Keterangan+")") // Catat ke daftar yang dilewati
			continue                                                      // Lewati tanpa menimpa
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) { // Error database selain "belum ada"
			c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa data hari libur di database"}) // Kirim error 500
			return
		}

		// Tanggal belum ada di database -> simpan sebagai baris hari libur baru
		libur := models.Holiday{
			Tanggal:    tgl,           // Tanggal format YYYY-MM-DD
			Keterangan: hasilMap[tgl], // Keterangan nama hari libur
		}
		if err := config.DB.Create(&libur).Error; err != nil { // Simpan baris baru ke tabel holidays
			c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan data hari libur hasil sinkronisasi"}) // Kirim error 500
			return
		}
		ditambahkan = append(ditambahkan, libur) // Catat ke daftar yang baru ditambahkan
	}

	// Kirim ringkasan hasil sinkronisasi ke admin dalam format JSON
	c.JSON(http.StatusOK, gin.H{
		"pesan":            "Sinkronisasi hari libur selesai",
		"tahun":            tahun,
		"total_ditemukan":  len(daftarTanggal),
		"total_ditambah":   len(ditambahkan),
		"total_dilewati":   len(dilewati),
		"data_ditambahkan": ditambahkan,
		"data_dilewati":    dilewati,
	})
}