package main

import (
	"flag"
	"os"

	"trades/business"
	"trades/constants"
	"trades/database"
	"trades/handlers"
	"trades/repositories"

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
		DSN = "host=localhost user=app password=app123 dbname=usersdb port=5433 sslmode=disable TimeZone=Asia/Shanghai"
	}

	PORT = os.Getenv("PORT")
	if PORT == "" {
		PORT = "8081"
	}

	db, err := database.GetConnection(DSN)
	if err != nil {
		log.Fatal().
			Err(err).
			Str("service", constants.Service).
			Msgf("unable to connect to the database %s", constants.Service)
	}
	log.Info().Str("service", constants.Service).Msg("database connection is established")

	positionRepo := repositories.NewPositionDB(db)
	netPositionService := business.NewNetPositionService(positionRepo)
	tradeHandler := handlers.NewNetPositionHandler(netPositionService)

	app := fiber.New()

	tradeGroup := app.Group("/api/v1/trade")
	tradeGroup.Post("/", tradeHandler.HandleTrade)

	log.Info().Str("port", PORT).Msg("starting HTTP server")
	if err := app.Listen(":" + PORT); err != nil {
		log.Fatal().Err(err).Msg("failed to start server")
	}
}
