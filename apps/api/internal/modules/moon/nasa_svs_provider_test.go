package moon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNASASVSProviderSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dialamoon/2026-06-18T05:00" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		resp := NASASVSPhaseData{
			Image: NASASVSImage{
				ID:       1168071,
				URL:      "https://svs.gsfc.nasa.gov/vis/a000000/a005500/a005587/frames/730x730_1x1_30p/moon.4038.jpg",
				AltText:  "An image of the moon",
				Width:    730,
				Height:   730,
			},
			Time:     "2026-06-18T05:00",
			Phase:    13.67,
			Age:      3.087,
			Diameter: 1955.2,
			Distance: 366574.0,
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	provider := NASASVSProvider{
		HTTPClient: server.Client(),
		BaseURL:    server.URL,
	}

	result, err := provider.GetMoonPhaseData(context.Background(), "2026-06-18T05:00")
	if err != nil {
		t.Fatal(err)
	}

	if result.Image.URL == "" {
		t.Fatal("Image.URL is empty")
	}
	if result.Age != 3.087 {
		t.Fatalf("Age = %f, want 3.087", result.Age)
	}
	if result.Distance != 366574.0 {
		t.Fatalf("Distance = %f, want 366574.0", result.Distance)
	}
}

func TestNASASVSProviderHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	provider := NASASVSProvider{
		HTTPClient: server.Client(),
		BaseURL:    server.URL,
	}

	_, err := provider.GetMoonPhaseData(context.Background(), "2026-06-18T05:00")
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
}

func TestNASASVSProviderEmptyImageURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := NASASVSPhaseData{
			Image: NASASVSImage{
				URL: "",
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	provider := NASASVSProvider{
		HTTPClient: server.Client(),
		BaseURL:    server.URL,
	}

	_, err := provider.GetMoonPhaseData(context.Background(), "2026-06-18T05:00")
	if err == nil {
		t.Fatal("expected error for empty image URL")
	}
}
