package moon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type NASASVSProvider struct {
	HTTPClient *http.Client
	BaseURL    string
}

func (p NASASVSProvider) GetMoonPhaseData(ctx context.Context, utcTimestamp string) (NASASVSPhaseData, error) {
	baseURL := strings.TrimRight(p.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://svs.gsfc.nasa.gov/api"
	}

	url := fmt.Sprintf("%s/dialamoon/%s", baseURL, utcTimestamp)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return NASASVSPhaseData{}, fmt.Errorf("create nasa svs request: %w", err)
	}

	client := p.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return NASASVSPhaseData{}, fmt.Errorf("call nasa svs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return NASASVSPhaseData{}, fmt.Errorf("nasa svs returned status %d", resp.StatusCode)
	}

	var result NASASVSPhaseData
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return NASASVSPhaseData{}, fmt.Errorf("decode nasa svs response: %w", err)
	}

	if strings.TrimSpace(result.Image.URL) == "" {
		return NASASVSPhaseData{}, fmt.Errorf("nasa svs response missing image url")
	}

	return result, nil
}
