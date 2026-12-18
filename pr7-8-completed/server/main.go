package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"
	"web_dev/db"
	"web_dev/router"

	"github.com/gofiber/fiber/v3"
)

//go:generate swag init -g main.go -o docs

// main - точка входа сервера MATERIAL_EXPRESS
//
//	@title		Material Express API
//	@version	1.0
//	@description	REST API интернет-магазина строительных материалов и
//	@description	инструментов «Материал Экспресс».
//	@description	Регистрация и вход — публичные эндпоинты; профиль и корзина
//	@description	защищены JWT (заголовок Authorization: Bearer <token>).
//	@description	Ошибки возвращаются в едином формате {"error": "<сообщение>"}.
//	@schemes		http https
//	@BasePath		/
//
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description	Введите значения вида "Bearer <JWT>" из /api/user/register или /api/user/login
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app := fiber.New(fiber.Config{
		ServerHeader: "MATERIAL_EXPRESS",
		AppName:      "MATERIAL_EXPRESS_APP",
		BodyLimit:    8 * 1024 * 1024,
		ErrorHandler: router.ErrorHandler,
	})

	router.Router(app)
	defer app.Shutdown()

	db.ConnectAndMigrate()
	go func(msg string) {
		log.Fatal(app.Listen(":8000"))
	}("App started at ':8000' port")

	<-ctx.Done()
	stop()

	log.Printf("RECEIVED CTRL+C SIGNAL!")
	if err := app.ShutdownWithTimeout(shutdownPeriod); err != nil {
		log.Fatalln("SHUTDOWN ERROR: ", err)
	}

}

const (
	shutdownPeriod = 10 * time.Second
)
