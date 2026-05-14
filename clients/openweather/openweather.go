package openweather

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type OpenWeatherClient struct {
	apiKey string
}

func New(apiKey string) *OpenWeatherClient {
	return &OpenWeatherClient{apiKey: apiKey}
}

// Метод получения координат по названию города
func (o *OpenWeatherClient) Coordinates(city string) (Coordinates, error) {
	url := "http:/" + "/api.openweathermap.org/geo/1.0/direct?q=%s&limit=1&appid=%s"

	res, err := http.Get(fmt.Sprintf(url, city, o.apiKey))
	if err != nil {
		return Coordinates{}, fmt.Errorf("error get coordinates: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return Coordinates{}, fmt.Errorf("error status code: %d", res.StatusCode)
	}

	var coordRes []coordinatesResponse
	err = json.NewDecoder(res.Body).Decode(&coordRes)
	if err != nil {
		return Coordinates{}, err
	}

	if len(coordRes) == 0 {
		return Coordinates{}, fmt.Errorf("error empty coordinates")
	}

	return Coordinates{
		Lat: coordRes[0].Lat,
		Lon: coordRes[0].Lon,
	}, nil
}

// Метод получения погоды по широте и долготе (в метрической системе Celsius)
func (o *OpenWeatherClient) Weather(lat, lon float64) (Weather, error) {
	url := "https:/" + "/api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&units=metric&appid=%s"

	res, err := http.Get(fmt.Sprintf(url, lat, lon, o.apiKey))
	if err != nil {
		return Weather{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return Weather{}, fmt.Errorf("error status code: %d", res.StatusCode)
	}

	var wRes weatherResponse
	err = json.NewDecoder(res.Body).Decode(&wRes)
	if err != nil {
		return Weather{}, err
	}

	return Weather{
		Temp: wRes.Main.Temp,
	}, nil
}
