package main

import (
	"flag"
	"os"
	"users-service/audit"
	"users-service/database"
	"users-service/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	// 👇 new imports
	adaptor "github.com/gofiber/adaptor/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	DSN   string
	PORT  string
	debug bool

	// 👇 define metric
	loginRequests = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "login_requests_total",
			Help: "Total number of login requests",
		},
	)
)

func init() {
	// 👇 register metric with Prometheus
	prometheus.MustRegister(loginRequests)
}

func main() {
	service := "users-service"
	flag.BoolVar(&debug, "debug", false, "sets log level to debug")
	flag.Parse()
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	DSN = os.Getenv("DSN")
	if DSN == "" {
		DSN = "host=pg user=app password=app123 dbname=usersdb port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	}
	PORT = os.Getenv("PORT")
	if PORT == "" {
		PORT = "8081"
	}

	db, err := database.GetConnection(DSN)
	userDB := database.NewUserDB(db)
	audit.StartAuditWorker(userDB)

	if err != nil {
		log.Fatal().
			Err(err).
			Str("service", service).
			Msgf("unable to connect to the database %s", service)
	}
	log.Info().Str("service", service).Msg("database connection is established")

	app := fiber.New()
	app.Get("/", handlers.Root)
	app.Get("ping", handlers.Ping)
	app.Get("/health", handlers.Health)

	userHandler := handlers.NewUserHandler(database.NewUserDB(db))
	user_group := app.Group("/api/v1/users")

	// 👇 Example: wrap login endpoint to count requests
	user_group.Post("/login", func(c *fiber.Ctx) error {
		loginRequests.Inc() // count login attempts
		return userHandler.CreateUser(c)
	})

	user_group.Get("/:id", userHandler.GetUserBy)
	user_group.Get("/all/:limit/:offset", userHandler.GetUsersByLimit)
	user_group.Patch("/:id", userHandler.UpdateUserDetails)
	user_group.Delete("/:id", userHandler.DeleteUserDetails)

	// 👇 add /metrics endpoint for Prometheus
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	// Run service
	app.Listen(":" + PORT)
}
