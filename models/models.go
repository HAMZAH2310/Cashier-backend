package models

import (
	"gorm.io/gorm"
)

type Product struct{
	gorm.Model
	Name 		string		`json:"name"`
	Price   float64		`json:"price"`
}

type Transaction struct{
	gorm.Model
	Name 		string 		`json:"name"`
	Total 	float64		`json:"total"`
}