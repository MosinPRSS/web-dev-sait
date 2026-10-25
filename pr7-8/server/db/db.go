package db

import (
	"fmt"
	"log"
	"os"
	"time"
	"web_dev/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DBConn *gorm.DB

// connect to PSQL server and run automigrations
func ConnectAndMigrate() {
	var (
		db  *gorm.DB
		err error
	)
	for i := 0; i < 5; i++ {
		db, err = gorm.Open(postgres.Open(dsn()), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err == nil {
			break
		}
		log.Printf("CONNECTION NOT ESTABLISHED, RETRY... (%d/5)\n", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Panicf("DATABASE CONNECTION ERROR, EXITING")
		log.Panicf("STACK AT THIS TIME:\n%s", err)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.Attr{},
		&models.Cart{},
		&models.CartItem{},
		&models.Image{},
		&models.UserImage{},
		&models.ProductImage{},
		&models.Favorite{},
	)
	if err != nil {
		log.Panicf("AUTOMIGRATE ERROR: %v", err)
	}

	DBConn = db

	// default user, categories, products & images
	log.Printf("CREATING NEW DEFAULT USER...")
	seedInitialData(db)
	seedProducts(db)
}

func seedInitialData(db *gorm.DB) {
	// 1. Default admin user
	adminEmail := os.Getenv("DEFAULT_ADMIN_EMAIL")
	if adminEmail == "" {
		adminEmail = "admin@material-express.ru"
	}
	adminPass := os.Getenv("DEFAULT_ADMIN_PASSWORD")
	if adminPass == "" {
		adminPass = "admin123"
	}

	var userCount int64
	db.Model(&models.User{}).Where("email = ?", adminEmail).Count(&userCount)
	if userCount == 0 {
		hashed, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
		if err == nil {
			admin := models.User{
				Name:     "Администратор",
				Email:    adminEmail,
				Password: string(hashed),
				Role:     "admin",
				Cart:     &models.Cart{},
			}
			if err := db.Create(&admin).Error; err != nil {
				log.Printf("Failed to seed default admin: %v", err)
			} else {
				log.Printf("Default admin user created: %s", adminEmail)
			}
		}
	}

	// 2. Default categories from client navigation
	defaultCategories := []struct {
		Name string
		Slug string
	}{
		{Name: "Стройматериалы", Slug: "stroymaterialy"},
		{Name: "Отделочные материалы", Slug: "otdelochnye-materialy"},
		{Name: "Окна и Двери", Slug: "okna-i-dveri"},
		{Name: "Инструменты", Slug: "instrumenty"},
		{Name: "Сантехника", Slug: "santehnika"},
	}

	for _, cat := range defaultCategories {
		var count int64
		db.Model(&models.Category{}).Where("slug = ?", cat.Slug).Count(&count)
		if count == 0 {
			db.Create(&models.Category{
				Name: cat.Name,
				Slug: cat.Slug,
			})
		}
	}
}

func dsn() string {

	dbUser := os.Getenv("POSTGRES_USER")
	dbPass := os.Getenv("POSTGRES_PASSWORD")
	dbName := os.Getenv("POSTGRES_DB")

	return fmt.Sprintf(
		"host=db user=%s password=%s dbname=%s port=5432 sslmode=disable TimeZone=Europe/Moscow",
		dbUser, dbPass, dbName,
	)
}
