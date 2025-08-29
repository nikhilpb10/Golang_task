package main

import (
	"flag"
	"orders/constants"
	"orders/database"
	"orders/router"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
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

	startRouter(db)
}

func startRouter(db *gorm.DB) {
	log.Info().Str("port", PORT).Msg("starting HTTP server")
	router := router.GetRouter(db)
	if err := router.Listen(":" + PORT); err != nil {
		log.Fatal().Err(err).Msg("failed to start server")
	}
}
