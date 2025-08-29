package main

import (
	"github.com/gofiber/fiber/v2"
)

func pingHandler(c *fiber.Ctx) error {
	return c.SendString("Hello world! how are you")
}

func main() {
	app := fiber.New()
	// app.Get("/", func(c *fiber.Ctx) error {
	// 	return c.Redirect("/ping")
	// })
	app.Get("/ping", pingHandler)
	app.Listen(":8080")

}
