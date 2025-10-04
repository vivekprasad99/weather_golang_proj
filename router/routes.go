package router

import (
	"net/http"

	"github.com/vivekprasad99/weather_golang_proj/controller"
)

var WeatherRoutes = Routes{
	Route{"Get temp of particular city", http.MethodGet, "/getWeather", controller.GetCityWeather},
}
