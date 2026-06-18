package moon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type ImageProvider interface {
	MoonPhaseImage(ctx context.Context, date string) (string, error)
}

type AstronomyAPIProvider struct {
	HTTPClient *http.Client
	AppID      string
	AppSecret  string
	BaseURL    string
}

func (p AstronomyAPIProvider) MoonPhaseImage(ctx context.Context, date string) (string, error) {
	if strings.TrimSpace(p.AppID) == "" || strings.TrimSpace(p.AppSecret) == "" {
		return "", fmt.Errorf("astronomyapi credentials are not configured")
	}
	baseURL := strings.TrimRight(p.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.astronomyapi.com"
	}

	body := astronomyAPIMoonPhaseRequest{
		Format: "png",
		Observer: astronomyAPIObserver{
			Latitude:  13.7563,
			Longitude: 100.5018,
			Date:      date,
		},
		View: astronomyAPIView{
			Type:        "portrait-simple",
			Orientation: "north-up",
		},
		Style: astronomyAPIStyle{
			MoonStyle:       "shaded",
			BackgroundStyle: "solid",
			BackgroundColor: "#0F1020",
			HeadingColor:    "#FFFFFF",
			TextColor:       "#D8D4FF",
		},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("marshal astronomyapi request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/v2/studio/moon-phase", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("create astronomyapi request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(p.AppID, p.AppSecret)

	client := p.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call astronomyapi: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("astronomyapi returned status %d", resp.StatusCode)
	}

	var decoded astronomyAPIMoonPhaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", fmt.Errorf("decode astronomyapi response: %w", err)
	}
	if strings.TrimSpace(decoded.Data.ImageURL) == "" {
		return "", fmt.Errorf("astronomyapi response missing imageUrl")
	}
	return decoded.Data.ImageURL, nil
}

type astronomyAPIMoonPhaseRequest struct {
	Format   string               `json:"format"`
	Observer astronomyAPIObserver `json:"observer"`
	View     astronomyAPIView     `json:"view"`
	Style    astronomyAPIStyle    `json:"style"`
}

type astronomyAPIObserver struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Date      string  `json:"date"`
}

type astronomyAPIView struct {
	Type        string `json:"type"`
	Orientation string `json:"orientation"`
}

type astronomyAPIStyle struct {
	MoonStyle       string `json:"moonStyle"`
	BackgroundStyle string `json:"backgroundStyle"`
	BackgroundColor string `json:"backgroundColor"`
	HeadingColor    string `json:"headingColor"`
	TextColor       string `json:"textColor"`
}

type astronomyAPIMoonPhaseResponse struct {
	Data struct {
		ImageURL string `json:"imageUrl"`
	} `json:"data"`
}
