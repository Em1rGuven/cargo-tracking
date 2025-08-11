package main

import (
	"cargoTracking/services"
	"cargoTracking/types"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"log"
	"os"
	"time"
)

func main() {
	app := fiber.New()

	go func() {
		ticker := time.NewTicker(150 * time.Second)
		defer ticker.Stop()

		roadBreak := time.After(1500 * time.Second)

		for {
			select {
			case <-ticker.C:
				data, err := os.ReadFile("data/cargo.json")
				if err != nil {
					log.Println(err)
				}
				var all types.AllCargos
				if err = json.Unmarshal(data, &all); err != nil {
					log.Println(err)
				}

				for id, cargo := range all.Packages {
					time.Sleep(time.Second * 3)
					if cargo.IsDone {
						continue
					}

					for i := 0; i < len(cargo.Route); i++ {
						if cargo.Route[i] == cargo.CurrentLocation {
							if i == len(cargo.Route)-1 {
								cargo.IsDone = true
								break
							}

							cargo.CurrentLocation = cargo.Route[i+1]
							log.Printf("Cargo %v is moved to %s", id, cargo.CurrentLocation)
							break
						}
					}

					jsonText, _ := json.MarshalIndent(cargo, "", "  ")
					if err = os.WriteFile("data/cargo.json", jsonText, 0644); err != nil {
						log.Println(err)
					}
				}

			case <-roadBreak:
				fmt.Println("Road break. To be continue after 1550 seconds.")
				time.Sleep(1550 * time.Second)
			}
		}
	}()

	app.Get("/", services.Welcome)

	app.Get("/cargos/all", services.ShowAll)
	app.Get("/cargos/:id", services.Show)

	log.Fatal(app.Listen(":3000"))
}
