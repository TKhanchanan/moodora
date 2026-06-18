package moon

import (
	"context"
	"fmt"
	"testing"
	"time"
)

type mockImageProvider struct {
	imageURL string
	err      error
	calls    int
}

func (p *mockImageProvider) MoonPhaseImage(ctx context.Context, date string) (string, error) {
	p.calls++
	if p.err != nil {
		return "", p.err
	}
	return p.imageURL, nil
}

type memoryByDateCache struct {
	values map[string]ByDateResponse
}

func (c *memoryByDateCache) GetByDate(ctx context.Context, key string) (ByDateResponse, bool, error) {
	if c.values == nil {
		return ByDateResponse{}, false, nil
	}
	value, ok := c.values[key]
	return value, ok, nil
}

func (c *memoryByDateCache) SetByDate(ctx context.Context, key string, value ByDateResponse, ttl time.Duration) error {
	if c.values == nil {
		c.values = map[string]ByDateResponse{}
	}
	c.values[key] = value
	return nil
}

func TestByDateAstronomyAPISuccessReturnsImageURL(t *testing.T) {
	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	provider := &mockImageProvider{imageURL: "https://cdn.example.test/moon.png"}
	service := NewService(nil, location)
	service.ConfigureByDate("astronomyapi", provider, nil, nil, time.Hour)

	response, err := service.ByDate(context.Background(), "2026-05-13", "Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}

	if response.ImageURL != provider.imageURL {
		t.Fatalf("ImageURL = %q, want %q", response.ImageURL, provider.imageURL)
	}
	if response.Source.FallbackUsed {
		t.Fatal("FallbackUsed = true, want false")
	}
	if response.MoonPhase == "" || response.Illumination == 0 || response.MoonAge == 0 {
		t.Fatalf("internal moon fields were not normalized: %+v", response)
	}
	if response.CalculationMethodVersion != AstronomyAPICalculationMethodVersion {
		t.Fatalf("CalculationMethodVersion = %q", response.CalculationMethodVersion)
	}
}

func TestByDateAstronomyAPIFailureFallsBackToInternalCalculation(t *testing.T) {
	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(nil, location)
	service.ConfigureByDate("astronomyapi", &mockImageProvider{err: fmt.Errorf("upstream down")}, nil, nil, time.Hour)

	response, err := service.ByDate(context.Background(), "2026-05-13", "Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}

	if response.ImageURL != "" {
		t.Fatalf("ImageURL = %q, want empty fallback image", response.ImageURL)
	}
	if !response.Source.FallbackUsed {
		t.Fatal("FallbackUsed = false, want true")
	}
	if response.MoonPhase == "" || response.MoonPhaseNameTh == "" || response.Interpretation == "" {
		t.Fatalf("fallback response missing normalized fields: %+v", response)
	}
}

func TestByDateInvalidDateReturnsError(t *testing.T) {
	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(nil, location)

	if _, err := service.ByDate(context.Background(), "13-05-2026", "Asia/Bangkok"); err == nil || err.Error() != "date must use YYYY-MM-DD" {
		t.Fatalf("err = %v, want date format error", err)
	}
}

func TestCacheKeyGeneration(t *testing.T) {
	got := CacheKey("astronomyapi", "Asia/Bangkok", "2026-05-13")
	want := "moon:by-date:astronomyapi:Asia/Bangkok:2026-05-13"
	if got != want {
		t.Fatalf("CacheKey = %q, want %q", got, want)
	}
}

func TestByDateUsesCache(t *testing.T) {
	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	cache := &memoryByDateCache{}
	provider := &mockImageProvider{imageURL: "https://cdn.example.test/moon.png"}
	service := NewService(nil, location)
	service.ConfigureByDate("astronomyapi", provider, nil, cache, time.Hour)

	if _, err := service.ByDate(context.Background(), "2026-05-13", "Asia/Bangkok"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ByDate(context.Background(), "2026-05-13", "Asia/Bangkok"); err != nil {
		t.Fatal(err)
	}

	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", provider.calls)
	}
}

func TestNormalizeByDateAddsThaiLabelsAndSource(t *testing.T) {
	result := PhaseResult{
		TargetDate:   "2026-05-13",
		Timezone:     "Asia/Bangkok",
		MoonPhase:    "waning_crescent",
		Illumination: 12.34,
		MoonAge:      26.78,
	}
	response := normalizeByDate(result, "https://cdn.example.test/moon.png", "test alt", 730, 730, "", 0, 0, 0, 0, 0, 0, 0, "astronomyapi", "astronomyapi", false)

	if response.MoonPhaseNameTh != "ข้างแรมเสี้ยว" {
		t.Fatalf("MoonPhaseNameTh = %q", response.MoonPhaseNameTh)
	}
	if response.Source.Provider != "astronomyapi" || response.Source.Name != "AstronomyAPI Studio Moon Phase" {
		t.Fatalf("source not normalized: %+v", response.Source)
	}
}

func TestByDateNASASVSSuccessReturnsImageAndData(t *testing.T) {
	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	nasaProvider := &mockNASASVSProvider{
		data: NASASVSPhaseData{
			Image: NASASVSImage{
				URL:      "https://svs.gsfc.nasa.gov/vis/test/moon.jpg",
				AltText:  "Moon on 2026-06-18",
				Width:    730,
				Height:   730,
			},
			Time:     "2026-06-18T05:00",
			Phase:    13.67,
			Age:      3.087,
			Diameter: 1955.2,
			Distance: 366574.0,
		},
	}
	service := NewService(nil, location)
	service.ConfigureByDate("nasa_svs", nil, nasaProvider, nil, time.Hour)

	response, err := service.ByDate(context.Background(), "2026-06-18", "Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}

	if response.ImageURL != nasaProvider.data.Image.URL {
		t.Fatalf("ImageURL = %q, want %q", response.ImageURL, nasaProvider.data.Image.URL)
	}
	if response.ImageAltText != "Moon on 2026-06-18" {
		t.Fatalf("ImageAltText = %q", response.ImageAltText)
	}
	if response.ResolvedTimeUTC != "2026-06-18T05:00" {
		t.Fatalf("ResolvedTimeUTC = %q", response.ResolvedTimeUTC)
	}
	if response.DistanceKm != 366574.0 {
		t.Fatalf("DistanceKm = %f", response.DistanceKm)
	}
	if response.Source.Provider != "nasa_svs" {
		t.Fatalf("Source.Provider = %q, want nasa_svs", response.Source.Provider)
	}
	if response.Source.Credit != "NASA Scientific Visualization Studio" {
		t.Fatalf("Source.Credit = %q", response.Source.Credit)
	}
	if response.Source.FallbackUsed {
		t.Fatal("FallbackUsed = true, want false")
	}
}

func TestByDateNASASVSFailureFallsBackToInternal(t *testing.T) {
	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	nasaProvider := &mockNASASVSProvider{err: fmt.Errorf("nasa down")}
	service := NewService(nil, location)
	service.ConfigureByDate("nasa_svs", nil, nasaProvider, nil, time.Hour)

	response, err := service.ByDate(context.Background(), "2026-06-18", "Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}

	if response.ImageURL != "" {
		t.Fatalf("ImageURL = %q, want empty fallback", response.ImageURL)
	}
	if !response.Source.FallbackUsed {
		t.Fatal("FallbackUsed = false, want true")
	}
	if response.Source.Provider != "internal" {
		t.Fatalf("Source.Provider = %q, want internal", response.Source.Provider)
	}
}

type mockNASASVSProvider struct {
	data NASASVSPhaseData
	err  error
}

func (p *mockNASASVSProvider) GetMoonPhaseData(ctx context.Context, utcTimestamp string) (NASASVSPhaseData, error) {
	if p.err != nil {
		return NASASVSPhaseData{}, p.err
	}
	return p.data, nil
}
