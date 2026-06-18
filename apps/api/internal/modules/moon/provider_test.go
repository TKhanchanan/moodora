package moon

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAstronomyAPIProviderMoonPhaseImage(t *testing.T) {
	var requestBody astronomyAPIMoonPhaseRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/studio/moon-phase" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("app-id:app-secret"))
		if got := r.Header.Get("Authorization"); got != wantAuth {
			t.Fatalf("Authorization = %q, want Basic credentials", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"imageUrl":"https://cdn.example.test/moon.png"}}`))
	}))
	defer server.Close()

	provider := AstronomyAPIProvider{
		HTTPClient: server.Client(),
		AppID:      "app-id",
		AppSecret:  "app-secret",
		BaseURL:    server.URL,
	}

	imageURL, err := provider.MoonPhaseImage(context.Background(), "2026-05-13")
	if err != nil {
		t.Fatal(err)
	}

	if imageURL != "https://cdn.example.test/moon.png" {
		t.Fatalf("imageURL = %q", imageURL)
	}
	if requestBody.Format != "png" || requestBody.Observer.Date != "2026-05-13" {
		t.Fatalf("request body not normalized: %+v", requestBody)
	}
	if requestBody.Observer.Latitude != 13.7563 || requestBody.Observer.Longitude != 100.5018 {
		t.Fatalf("observer = %+v", requestBody.Observer)
	}
	if requestBody.Style.BackgroundColor != "#0F1020" || requestBody.Style.TextColor != "#D8D4FF" {
		t.Fatalf("style = %+v", requestBody.Style)
	}
}
