package config

import (
	"fmt"
	"log"

	"week5day1/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB


func ConnectDB(){

	dsn := "postgres://snehamittal@localhost:5432/blogdb?sslmode=disable"


	fmt.Println(dsn)


	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})


	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}


	DB = db


	db.AutoMigrate(&models.User{})


	fmt.Println("Database Connected Successfully")
}