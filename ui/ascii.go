package ui

import "fmt"

func DrawWeather(desc string) {
	switch desc {
	case "Sunny":
		fmt.Println("☀️")
	case "Cloudy":
		fmt.Println("☁️☁️")
	case "Rain":
		fmt.Println("🌧️🌧️")
	default:
		fmt.Println("🌍")
	}
}
