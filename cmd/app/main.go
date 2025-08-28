package main

import (
	"email-send/configs"
	"email-send/internal/app"
)

func main() {
	config, err := configs.GetConfig()
	if err != nil {
		panic(err)
	}
	app.Run(config)
}
