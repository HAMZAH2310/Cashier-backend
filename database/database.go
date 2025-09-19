package database

import (
	"cashier/models"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(){
	dsn := "host=localhost user=postgres password='YOURPASSWORD' dbname=cashier_db port=5432 sslmode=disable"

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil{
		panic("Gagal Koneksi ke database: " + err.Error())
	}
	fmt.Println("Berhasil koneksi ke database")
}

func Migrate(){
	DB.AutoMigrate(&models.Product{}, &models.Transaction{})
	fmt.Println("Migrasi Tabel Selesai")
}