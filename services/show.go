package services

import (
	"cargoTracking/types"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"log"
	"os"
)

func ShowAll(c *fiber.Ctx) error {
	data, err := os.ReadFile("data/cargos.json")
	if err != nil {
		log.Println(err)
	}

	var all types.AllCargos
	if err = json.Unmarshal(data, &all); err != nil {
		log.Println(err)
	}

	return c.JSON(all)
}

func Show(c *fiber.Ctx) error {
	id := c.Params("id")

	data, err := os.ReadFile("data/cargos.json")
	if err != nil {
		log.Println(err)
	}

	var all types.AllCargos
	if err = json.Unmarshal(data, &all); err != nil {
		log.Println(err)
	}

	if _, ok := all.Packages[id]; !ok {
		return c.Status(404).JSON(fiber.Map{
			"message": "No such package with id: " + id,
		})
	}

	return c.JSON(all.Packages[id])
}
