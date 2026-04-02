package main

import (
	"fmt"
	"os"
	"weather-cli/ui"
	"weather-cli/weather"
)

func main() {
	city := "Amsterdam"

	if len(os.Args) > 1 {
		city = os.Args[1]
	}

	data, err := weather.GetWeather(city)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if data == nil || len(data.CurrentCondition) == 0 {
		fmt.Println("No weather data")
		return
	}

	condition := data.CurrentCondition[0]

	if len(condition.WeatherDesc) == 0 {
		fmt.Println("No weather description")
		return
	}

	temp := data.CurrentCondition[0].TempC
	desc := data.CurrentCondition[0].WeatherDesc[0].Value

	fmt.Printf("\n%s: %s°C (%s)\n", city, temp, desc)

	ui.DrawWeather(desc)
}
