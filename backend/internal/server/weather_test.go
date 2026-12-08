package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/weather"
)

// fakeWeather returns a fixed forecast or error.
type fakeWeather struct {
	forecast weather.Forecast
	err      error
}

func (f *fakeWeather) Forecast(context.Context) (weather.Forecast, error) {
	return f.forecast, f.err
}

func sampleForecast() weather.Forecast {
	return weather.Forecast{
		Location: "Copenhagen",
		Current:  weather.Current{Temperature: 4.2, WindSpeed: 14.5, Code: 3, Description: "Overcast"},
		Days: []weather.Day{
			{Date: "2026-12-08", TemperatureMax: 6.1, TemperatureMin: 1.2, Precipitation: 2.3, Code: 61, Description: "Rain"},
		},
	}
}

func weatherRouter(t *testing.T, w WeatherProvider) *gin.Engine {
	t.Helper()
	return newTestRouterWithDeps(t, Deps{Searcher: &fakeSearcher{}, Users: &fakeUsers{}, Weather: w})
}

func TestWeatherPage(t *testing.T) {
	rec := get(newTestRouterWithDeps(t, Deps{Searcher: &fakeSearcher{}, Users: &fakeUsers{}}), "/weather")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"<title>Weather - ¿Who Knows?</title>",
		"Now in Copenhagen",
		"Overcast, 4.2 °C, wind 14 km/h",
		"<td>2026-12-08</td>",
		"<td>Rain</td>",
		"Open-Meteo.com",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("expected %q on the page", want)
		}
	}
}

func TestWeatherPageWhenUnavailable(t *testing.T) {
	rec := get(weatherRouter(t, &fakeWeather{err: weather.ErrUnavailable}), "/weather")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected the page to render with status %d, got %d", http.StatusOK, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `id="weather-error"`) {
		t.Error("expected an error message on the page")
	}
}

func TestAPIWeather(t *testing.T) {
	rec := get(weatherRouter(t, &fakeWeather{forecast: sampleForecast()}), "/api/weather")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	var body struct {
		Data weather.Forecast `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body.Data.Location != "Copenhagen" || len(body.Data.Days) != 1 || body.Data.Current.Temperature != 4.2 {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestAPIWeatherWhenUnavailable(t *testing.T) {
	rec := get(weatherRouter(t, &fakeWeather{err: errors.New("connection refused")}), "/api/weather")

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
	if strings.Contains(rec.Body.String(), "connection refused") {
		t.Fatal("internal error details must not be sent to the client")
	}
	var body RequestValidationError
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unexpected body %s (%v)", rec.Body.String(), err)
	}
}

func TestFooterLinksToWeather(t *testing.T) {
	if body := get(newTestRouter(t, &fakeSearcher{}), "/").Body.String(); !strings.Contains(body, `href="/weather"`) {
		t.Error("expected a link to the weather page")
	}
}
