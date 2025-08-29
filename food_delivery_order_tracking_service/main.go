package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"order/constants"
	"order/database"
	"order/kafka"
	"order/models"
	"order/repositories"
	"order/router"

	fiberprometheus "github.com/ansrivas/fiberprometheus/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var (
	DSN          string
	PORT         string
	KafkaBrokers string
	KafkaTopic   string
	KafkaGroupID string
	debug        bool
)

func main() {
	flag.BoolVar(&debug, "debug", false, "sets log level to debug")
	flag.Parse()
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	DSN = getenvDefault("DSN", "host=postgres user=app password=app123 dbname=ordersdb port=5432 sslmode=disable TimeZone=UTC")
	PORT = getenvDefault("PORT", "8081")
	KafkaBrokers = getenvDefault("KAFKA_BROKERS", "kafka:9092")
	KafkaTopic = getenvDefault("KAFKA_TOPIC", "orders.v1")
	KafkaGroupID = getenvDefault("KAFKA_GROUP_ID", "orders-consumer")

	db, err := database.GetConnection(DSN)
	if err != nil {
		log.Fatal().Err(err).Str("service", constants.Service).Msg("unable to connect to the database")
	}
	log.Info().Str("service", constants.Service).Msg("database connection is established")

	if err := db.AutoMigrate(&models.Orders{}, &models.Order_Event{}); err != nil {
		log.Fatal().Err(err).Str("service", constants.Service).Msg("failed to run automigrate")
	}
	log.Info().Msg("database migration complete")

	brokers := strings.Split(KafkaBrokers, ",")
	pub := kafka.NewWriter(brokers, KafkaTopic)
	ctx, cancel := context.WithCancel(context.Background())
	stopConsumer := kafka.StartConsumer(ctx, brokers, KafkaGroupID, KafkaTopic, repositories.NewOrderRepository(db))

	app := fiber.New()
	prom := fiberprometheus.New("food-delivery-app")
	prom.RegisterAt(app, "/metrics")
	app.Use(prom.Middleware)

	router.SetupRoutes(app, db, pub)

	go func() {
		log.Info().Msgf("starting server on port %s", PORT)
		if err := app.Listen(":" + PORT); err != nil {
			log.Fatal().Err(err).Msg("server exited")
		}
	}()

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, syscall.SIGINT, syscall.SIGTERM)
	<-sigc

	log.Info().Msg("shutting down ...")
	cancel()
	_ = stopConsumer()
	_ = pub.Close()
	_ = app.Shutdown()
	time.Sleep(200 * time.Millisecond)
	log.Info().Msg("bye")
}

func getenvDefault(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
