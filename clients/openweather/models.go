package openweather

// Структура для анмаршалинга ответа Geocoding API (массив таких структур)
type coordinatesResponse struct {
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

// Внутренняя структура, которую использует и возвращает наш обработчик
type Coordinates struct {
	Lat float64
	Lon float64
}

// Структура для анмаршалинга ответа Weather API
type weatherResponse struct {
	Main struct {
		Temp float64 `json:"temp"`
	} `json:"main"`
}

// Внутренняя структура для передачи данных о температуре
type Weather struct {
	Temp float64
}
