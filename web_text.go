package main

import "strings"

// Labels are translated at render time so stored values and API responses stay stable.
var webLabels = map[string]string{
	"pending":               "Menunggu",
	"active":                "Terdaftar", // key installed on the node; live use is "active recently"
	"revoking":              "Sedang dicabut",
	"revoked":               "Dicabut",
	"removed":               "Dihapus",
	"refused":               "Ditolak",
	"active recently":       "Baru aktif",
	"never seen":            "Belum pernah terdeteksi",
	"inactive":              "Tidak aktif",
	"peer removed":          "Peer sudah dihapus",
	"not observed recently": "Belum terpantau",
	"operational":           "Beroperasi",
	"degraded":              "Terganggu",
	"unconfigured":          "Belum dikonfigurasi",
	"unreachable":           "Tidak terjangkau",
	"error":                 "Bermasalah",
	"admin":                 "Admin",
	"user":                  "Pengguna",
	"laptop":                "Laptop",
	"phone":                 "Ponsel",
	"tablet":                "Tablet",
	"desktop":               "Komputer",
	"other":                 "Lainnya",

	"reconciler":              "Sistem",
	"login":                   "Masuk",
	"login_failed":            "Gagal masuk",
	"logout":                  "Keluar",
	"user_created":            "Akun dibuat",
	"user_deactivated":        "Akun dinonaktifkan",
	"user_reactivated":        "Akun diaktifkan kembali",
	"admin_bootstrap":         "Admin awal dibuat",
	"password_changed":        "Kata sandi diubah",
	"password_reset":          "Kata sandi diatur ulang",
	"regenerated":             "Konfigurasi dibuat ulang",
	"region_opened":           "Wilayah dibuka untuk perangkat baru",
	"region_closed":           "Wilayah ditutup untuk perangkat baru",
	"node_tested":             "Koneksi SSH node diuji",
	"node_resync":             "Sinkronisasi node diminta",
	"drift_removal_requested": "Penghapusan peer diminta",
	"drift_removed":           "Peer di luar pengelolaan dihapus",
	"drift_removal_refused":   "Penghapusan peer ditolak",
	"command line":            "Baris perintah",
	"account deactivated":     "Akun dinonaktifkan",

	"No driver configured": "Driver node belum dikonfigurasi.",
	"Set SISMULNET_SSH_TARGET to a restricted SSH config alias": "Atur SISMULNET_SSH_TARGET ke alias SSH terbatas.",
	"Invalid SSH alias": "Alias SSH tidak valid.",
	"SSH status failed; check host trust, restricted account and connectivity": "Gagal membaca status lewat SSH. Periksa identitas host, akun terbatas, dan koneksi.",
	"Oversized node response":                                                 "Respons node terlalu besar.",
	"Invalid node status response":                                            "Respons status node tidak valid.",
	"Invalid trailing node response":                                          "Ada data tambahan yang tidak valid dalam respons node.",
	"Incomplete or invalid node status response":                              "Respons status node tidak lengkap atau tidak valid.",
	"Invalid peer status response":                                            "Respons status peer tidak valid.",
	"SSH reachable; WireGuard interface or service is down":                   "SSH bisa dijangkau, tetapi antarmuka atau layanan WireGuard berhenti.",
	"WireGuard interface and service running; verify peer traffic separately": "Antarmuka dan layanan WireGuard berjalan. Periksa trafik perangkat secara terpisah.",
	"Simulated node failure":                                                  "Node simulasi gagal merespons.",
	"Simulated node (FakeDriver); no real WireGuard traffic":                  "Node ini memakai FakeDriver dan tidak membawa trafik WireGuard.",
	"simulated node apply failure":                                            "Node simulasi gagal memasang peer.",
	"simulated node remove failure":                                           "Node simulasi gagal menghapus peer.",
	"node observation unavailable":                                            "Status node belum bisa diperiksa.",
	"node server key differs from database":                                   "Kunci publik node berbeda dari catatan di basis data.",
	"node did not confirm the requested peer state":                           "Node belum mengonfirmasi perubahan peer.",
	"node did not confirm drift removal":                                      "Node belum mengonfirmasi penghapusan peer.",
	"management SSH is not configured":                                        "SSH pengelolaan belum dikonfigurasi.",
	"invalid management SSH alias":                                            "Alias SSH pengelolaan tidak valid.",
	"management SSH operation failed; retry retained":                         "Operasi SSH pengelolaan gagal dan akan dicoba lagi.",
	"management operation was not acknowledged":                               "Operasi pengelolaan belum dikonfirmasi node.",
	"invalid managed peer":                                                    "Peer terkelola tidak valid.",
	"invalid drift peer":                                                      "Peer di luar pengelolaan tidak valid.",
}

func webLabel(value string) string {
	if label, ok := webLabels[value]; ok {
		return label
	}
	if code, ok := strings.CutPrefix(value, "node rejected peer operation: "); ok {
		return "Node menolak operasi peer (" + code + ")."
	}
	if code, ok := strings.CutPrefix(value, "node could not complete the operation: "); ok {
		return "Node gagal menyelesaikan operasi (" + code + ")."
	}
	return value
}

func regionLabel(name string) string {
	if name == "Local WSL2 prototype" {
		return "Node lokal WSL2"
	}
	return name
}
