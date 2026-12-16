package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"time"
)

func main() {
	initDB()

	shutdownCh := make(chan struct{})
	appDir, err := getAppDir()

	if err != nil {
		log.Fatal("Gagal menentukan lokasi aplikasi:", err)
	}

	staticDir := filepath.Join(appDir, "static")

	http.Handle(
		"/static/", http.StripPrefix(
			"/static/", http.FileServer(
				http.Dir(staticDir),
			),
		),
	)

	// LOGIN
	http.HandleFunc("/login", loginHandler)

	// DASHBOARD
	http.HandleFunc("/", homeHandler)

	// PROFIL
	http.HandleFunc("/profil", requireLogin(profilHandler))
	http.HandleFunc("/profil/ubah-password", requireLogin(ubahPasswordHandler))

	// KELOLA USER
	http.HandleFunc("/kelola-user", requireSuperAdmin(kelolaUserHandler))

	// LOG KEGIATAN
	http.HandleFunc("/log-kegiatan", requireSuperAdmin(logKegiatanHandler))

	// RESET PASSWORD ADMIN
	http.HandleFunc("/kelola-user/reset-password", requireSuperAdmin(resetAdminPasswordHandler))

	// LOGOUT
	http.HandleFunc("/logout", logoutHandler)

	// KELUAR APLIKASI
	http.HandleFunc("/keluar-aplikasi", func(w http.ResponseWriter, r *http.Request) {
		keluarAplikasiHandler(w, r, shutdownCh)
	})

	// BARANG
	http.HandleFunc("/barang", requireLogin(barangHandler))
	http.HandleFunc("/barang/tambah", requireLogin(tambahBarangHandler))
	http.HandleFunc("/barang/edit", requireLogin(editBarangHandler))
	http.HandleFunc("/barang/hapus", requireLogin(hapusBarangHandler))
	http.HandleFunc("/barang/detail", requireLogin(detailBarangHandler))

	// KATEGORI
	http.HandleFunc("/kategori", requireLogin(kategoriHandler))
	http.HandleFunc("/kategori/tambah", requireLogin(tambahKategoriHandler))
	http.HandleFunc("/kategori/edit", requireLogin(editKategoriHandler))
	http.HandleFunc("/kategori/hapus", requireLogin(hapusKategoriHandler))

	// BARANG MASUK
	http.HandleFunc("/barang-masuk", requireLogin(barangMasukHandler))

	// BARANG KELUAR
	http.HandleFunc("/barang-keluar", requireLogin(barangKeluarHandler))

	// LAPORAN
	http.HandleFunc("/export/barang", requireLogin(exportBarangExcelHandler))

	serverAddr := "127.0.0.1:8080"
	serverURL := "http://" + serverAddr

	listener, err := net.Listen("tcp", serverAddr)
	if err != nil {
		log.Fatal("Gagal memulai server:", err)
	}

	server := &http.Server{
		Addr:    serverAddr,
		Handler: http.DefaultServeMux,
	}

	log.Println("Server berjalan di", serverURL)

	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Println("Server berhenti:", err)
		}
	}()

	openBrowser(serverURL)

	// Menunggu perintah keluar Aplikasi
	<-shutdownCh

	// Menghentikan server secara teratur
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Println("Gagal menghentikan server:", err)
	}

	// Menutup koneksi database
	if err := db.Close(); err != nil {
		log.Println("Gagal menutup koneksi database:", err)
	}

	log.Println("Aplikasi SIPACAR berhasil dihentikan.")
}

func openBrowser(url string) {
	err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	if err != nil {
		log.Println("Gagal membuka browser:", err)
	}
}
