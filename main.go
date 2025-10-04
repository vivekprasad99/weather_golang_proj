package main

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/vivekprasad99/weather_golang_proj/router"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		fmt.Println("not able to Load", err)
		return
	}
	router.Routing()
}
