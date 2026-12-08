package main

import (
	"fmt"
	"io"
	"net"
)

func writeStartupBanner(out io.Writer, address string) {
	host, port, _ := net.SplitHostPort(address)
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	fmt.Fprintf(out, `
   APRESI
    _    ____  ____  _____ ____ ___
   / \  |  _ \|  _ \| ____/ ___|_ _|
  / _ \ | |_) | |_) |  _| \___ \| |
 / ___ \|  __/|  _ <| |___ ___) | |
/_/   \_\_|   |_| \_\_____|____/___|

  Penilaian Apresiasi Karyawan
  --------------------------------------------------
  Status  : Aplikasi berjalan
  Alamat  : %s
  Port    : %s
  Buka    : http://%s
  --------------------------------------------------
  PENTING: JANGAN TUTUP TERMINAL INI.
  Menutup terminal akan menghentikan aplikasi.
  Tekan Ctrl+C untuk menghentikan dengan aman.
  --------------------------------------------------

`, address, port, net.JoinHostPort(host, port))
}
