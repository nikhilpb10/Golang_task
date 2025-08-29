package main

import (
	"flag"
	"os"
	"strings"

	"payment/constants"
	"payment/database"
	"payment/kafka"
	"payment/models"
	"payment/router"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var (
	DSN   string
	PORT  string
	debug bool
)

func main() {
	flag.BoolVar(&debug, "debug", false, "sets log level to debug")
	flag.Parse()
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	DSN = os.Getenv("DSN")
	if DSN == "" {
		DSN = `host=localhost user=app password=app123 dbname=paymentdb port=5433 sslmode=disable`
	}

	PORT = os.Getenv("PORT")
	if PORT == "" {
		PORT = "8083"
	}

	SEEDS := os.Getenv("KAFKA_BROKERS")
	if SEEDS == "" {
		SEEDS = "localhost:19092,localhost:29092,localhost:39092"
	}

	db, err := database.GetConnection(DSN)
	if err != nil {
		log.Fatal().Msg("unable to connect to the database..." + err.Error())
		return
	}
	log.Info().Str("service", constants.Service).Msg("database connection is established")

	if err := db.AutoMigrate(&models.Payments{}); err != nil {
		log.Fatal().
			Err(err).
			Str("service", constants.Service).
			Msg("failed to run automigrate")
	}
	log.Info().Msg("database migration complete")

	msgPaymentsProcessed := kafka.NewMessaging("payments.processed", strings.Split(SEEDS, ","))
	go msgPaymentsProcessed.ProduceRecords()

	userOrdersConsumer := kafka.NewConsumer("userorders.created", strings.Split(SEEDS, ","))

	app := fiber.New()

	router.SetupRoutes(app, db, msgPaymentsProcessed.ChMessaging, userOrdersConsumer)

	log.Info().Msgf("starting server on port %s", PORT)
	log.Fatal().Err(app.Listen(":" + PORT)).Msg("server exited")
}
