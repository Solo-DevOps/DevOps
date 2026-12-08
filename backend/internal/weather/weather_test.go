package weather

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

const sampleResponse = `{
  "latitude": 55.68,
  "longitude": 12.57,
  "current": {"time": "2026-12-08T10:00", "interval": 900, "temperature_2m": 4.2, "weather_code": 3, "wind_speed_10m": 14.5},
  "daily": {
    "time": ["2026-12-08", "2026-12-09"],
    "weather_code": [61, 0],
    "temperature_2m_max": [6.1, 5.4],
    "temperature_2m_min": [1.2, 0.8],
    "precipitation_sum": [2.3, 0.0]
  }
}`

var copenhagen = Location{Name: "Copenhagen", Latitude: 55.6761, Longitude: 12.5683}

// fakeAPI serves body with status and counts the requests.
func fakeAPI(t *testing.T, status int, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v1/forecast" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("latitude") != "55.6761" || q.Get("longitude") != "12.5683" || q.Get("timezone") == "" {
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func TestForecastParsesTheResponse(t *testing.T) {
	server, _ := fakeAPI(t, http.StatusOK, sampleResponse)

	forecast, err := NewClient(server.URL, copenhagen, time.Minute).Forecast(context.Background())
	if err != nil {
		t.Fatalf("Forecast returned an error: %v", err)
	}
	if forecast.Location != "Copenhagen" {
		t.Errorf("unexpected location %q", forecast.Location)
	}
	if forecast.Current.Temperature != 4.2 || forecast.Current.WindSpeed != 14.5 || forecast.Current.Description != "Overcast" {
		t.Errorf("unexpected current weather: %+v", forecast.Current)
	}
	if len(forecast.Days) != 2 {
		t.Fatalf("expected 2 days, got %d", len(forecast.Days))
	}
	want := Day{Date: "2026-12-08", TemperatureMax: 6.1, TemperatureMin: 1.2, Precipitation: 2.3, Code: 61, Description: "Rain"}
	if forecast.Days[0] != want {
		t.Errorf("expected %+v, got %+v", want, forecast.Days[0])
	}
}

func TestForecastIsCached(t *testing.T) {
	server, calls := fakeAPI(t, http.StatusOK, sampleResponse)
	client := NewClient(server.URL, copenhagen, 10*time.Minute)
	now := time.Now()
	client.now = func() time.Time { return now }

	for range 5 {
		if _, err := client.Forecast(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("expected 1 API call within the TTL, got %d", calls.Load())
	}

	now = now.Add(11 * time.Minute)
	if _, err := client.Forecast(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected a new API call after the TTL, got %d calls", calls.Load())
	}
}

func TestStaleForecastIsServedWhenTheAPIFails(t *testing.T) {
	var failing atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if failing.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(sampleResponse))
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.URL, copenhagen, time.Minute)
	now := time.Now()
	client.now = func() time.Time { return now }
	first, err := client.Forecast(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	failing.Store(true)
	now = now.Add(time.Hour)
	second, err := client.Forecast(context.Background())
	if err != nil {
		t.Fatalf("expected the cached forecast, got error %v", err)
	}
	if second.Current != first.Current {
		t.Fatal("expected the previous forecast while the API fails")
	}
}

func TestForecastErrors(t *testing.T) {
	tests := map[string]struct {
		status int
		body   string
	}{
		"server error":         {http.StatusInternalServerError, `{"error": true}`},
		"rate limited":         {http.StatusTooManyRequests, `{"error": true}`},
		"invalid JSON":         {http.StatusOK, `not json`},
		"missing daily data":   {http.StatusOK, `{"current": {}, "daily": {}}`},
		"inconsistent lengths": {http.StatusOK, `{"daily": {"time": ["a", "b"], "weather_code": [1], "temperature_2m_max": [1, 2], "temperature_2m_min": [1, 2], "precipitation_sum": [0, 0]}}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			server, _ := fakeAPI(t, tc.status, tc.body)
			_, err := NewClient(server.URL, copenhagen, time.Minute).Forecast(context.Background())
			if !errors.Is(err, ErrUnavailable) {
				t.Fatalf("expected ErrUnavailable, got %v", err)
			}
		})
	}
}

func TestForecastTimesOut(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		<-release
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })

	client := NewClient(server.URL, copenhagen, time.Minute)
	client.http.Timeout = 50 * time.Millisecond

	start := time.Now()
	if _, err := client.Forecast(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("expected the request to time out quickly")
	}
}

func TestUnreachableAPI(t *testing.T) {
	_, err := NewClient("http://127.0.0.1:1", copenhagen, time.Minute).Forecast(context.Background())
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
}

func TestDescribe(t *testing.T) {
	for code, want := range map[int]string{0: "Clear sky", 3: "Overcast", 63: "Rain", 95: "Thunderstorm", 1234: "Unknown"} {
		if got := Describe(code); got != want {
			t.Errorf("Describe(%d) = %q, want %q", code, got, want)
		}
	}
}
