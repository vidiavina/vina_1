package main

import "fmt"

func main() {
	fmt.Print("Harga Barang:", hargaBrg, "\n Uang Pembeli: ", uangBuyer, "\n")
	if uangBuyer < hargaBrg {
		fmt.Print("[SISTEM]: Transaksi Ditolak! Uang Kurang ", hargaBrg-uangBuyer)
	} else {
		fmt.Print("[SISTEM]: Transaksi Berhasil. Kembalian anda:  ", uangBuyer-hargaBrg)
	}
}

var hargaBrg int = 25000
var uangBuyer int = 30000
var cek int
