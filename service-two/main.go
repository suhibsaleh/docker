package main

import (
	"fmt"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!, service two")
	})

	if err := Playground(); err != nil {
		log.Fatal("failed to run playground: ")
	}

	if err := InitDatabase(); err != nil {
		log.Fatal("failed to init database")
	}

	log.Fatal(app.Listen(":3001"))
}

func InitDatabase() error {
	connStr := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s search_path=%s",
		"db",
		"postgres",
		"postgres",
		"appdb",
		"5432",
		"disable",
		"public",
	)
	_, err := gorm.Open(postgres.Open(connStr), &gorm.Config{TranslateError: true})

	if err != nil {
		log.Fatal(err)
	}
	log.Info("Connected to database")
	return err

}

func Playground() error {
	err := os.WriteFile("/shared/service-two", []byte("hello"), 0644)
	if err != nil {
		log.Fatal(err)
	}

	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error getting current directo	ry:", err)
	}

	fmt.Println("Current directory:", dir)
	return err
}
