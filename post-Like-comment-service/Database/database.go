package database

import (
	"assigment_3/Entities"

	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	Db         *gorm.DB
	JwtSecret   []byte

)


func SetupDatabase() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")

	if host == "" || port == "" || user == "" || password == "" || name == "" || sslmode == "" {
		log.Fatal("One or more required DB environment variables are missing")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host, user, password, name, port, sslmode,
	)

	var err error
	Db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}


	if err := Db.AutoMigrate( &Entities.User{}, &Entities.Post{}, &Entities.Like{}, &Entities.Comment{}); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}
}

