package server

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/weather"
)

// WeatherProvider returns the weather forecast. Implemented by weather.Client.
type WeatherProvider interface {
	Forecast(ctx context.Context) (weather.Forecast, error)
}

// StandardResponse is the body of GET /api/weather (StandardResponse in the OpenAPI spec).
type StandardResponse struct {
	Data any `json:"data"`
}

// weatherPage renders the weather page (GET /weather). If the forecast is
// unavailable the page still renders, with a message instead of the forecast.
// @Summary Serve Weather Page
// @ID serve_weather_page_weather_get
// @Produce html
// @Success 200 {string} string "Successful Response"
// @Router /weather [get]
func (h handlers) weatherPage(c *gin.Context) {
	data := gin.H{"Title": "Weather"}
	forecast, err := h.weather.Forecast(c.Request.Context())
	if err != nil {
		log.Printf("weather page: %v", err)
	} else {
		data["Forecast"] = forecast
	}
	h.render(c, "weather.html", data)
}

// apiWeather handles GET /api/weather.
//
//   - 200: the forecast in data
//   - 503: the weather service is unavailable and no forecast is cached
//
// @Summary Weather
// @ID weather_api_weather_get
// @Tags weather
// @Produce json
// @Success 200 {object} StandardResponse "Successful Response"
// @Failure 503 {object} RequestValidationError "Weather service unavailable"
// @Router /api/weather [get]
func (h handlers) apiWeather(c *gin.Context) {
	forecast, err := h.weather.Forecast(c.Request.Context())
	if err != nil {
		log.Printf("api weather: %v", err)
		c.JSON(http.StatusServiceUnavailable, RequestValidationError{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "The weather forecast is unavailable right now. Please try again later.",
		})
		return
	}
	c.JSON(http.StatusOK, StandardResponse{Data: forecast})
}
