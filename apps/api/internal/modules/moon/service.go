package moon

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type MoonPhaseProvider interface {
	GetMoonPhaseData(ctx context.Context, utcTimestamp string) (NASASVSPhaseData, error)
}

type Service struct {
	repo          *Repository
	location      *time.Location
	calculator    Calculator
	now           func() time.Time
	providerName  string
	imageProvider ImageProvider
	nasaProvider  MoonPhaseProvider
	byDateCache   ByDateCache
	cacheTTL      time.Duration
}

func NewService(repo *Repository, location *time.Location) *Service {
	return &Service{
		repo:         repo,
		location:     location,
		calculator:   Calculator{},
		now:          time.Now,
		providerName: "internal",
	}
}

func (s *Service) ConfigureByDate(providerName string, imageProvider ImageProvider, nasaProvider MoonPhaseProvider, cache ByDateCache, cacheTTL time.Duration) {
	providerName = strings.ToLower(strings.TrimSpace(providerName))
	if providerName == "" {
		providerName = "internal"
	}
	s.providerName = providerName
	s.imageProvider = imageProvider
	s.nasaProvider = nasaProvider
	s.byDateCache = cache
	s.cacheTTL = cacheTTL
}

func (s *Service) Today(ctx context.Context, userID string) (ReportResponse, error) {
	result := s.calculator.Calculate(s.now(), s.location)
	interpretation := BuildInterpretation(result.MoonPhase)
	return s.repo.SaveReport(ctx, userID, nil, result, interpretation, InternalCalculationSource())
}

func (s *Service) Birthday(ctx context.Context, userID string, req BirthdayRequest) (ReportResponse, error) {
	timezone := strings.TrimSpace(req.Timezone)
	location := s.location
	if timezone != "" {
		loaded, err := time.LoadLocation(timezone)
		if err != nil {
			return ReportResponse{}, fmt.Errorf("invalid timezone")
		}
		location = loaded
	}
	if location == nil {
		location = time.UTC
	}

	birthDate := strings.TrimSpace(req.BirthDate)
	if birthDate == "" {
		return ReportResponse{}, fmt.Errorf("birthDate is required")
	}
	target, err := ParseDateInLocation(birthDate, location)
	if err != nil {
		return ReportResponse{}, err
	}

	result := s.calculator.Calculate(target, location)
	interpretation := BuildInterpretation(result.MoonPhase)
	return s.repo.SaveReport(ctx, userID, &birthDate, result, interpretation, InternalCalculationSource())
}

func (s *Service) GetReport(ctx context.Context, id string) (ReportResponse, error) {
	return s.repo.GetReport(ctx, id)
}

func (s *Service) ByDate(ctx context.Context, date string, timezone string) (ByDateResponse, error) {
	date = strings.TrimSpace(date)
	if date == "" {
		return ByDateResponse{}, fmt.Errorf("date is required")
	}

	timezone = strings.TrimSpace(timezone)
	location := s.location
	if timezone != "" {
		loaded, err := time.LoadLocation(timezone)
		if err != nil {
			return ByDateResponse{}, fmt.Errorf("invalid timezone")
		}
		location = loaded
	}
	if location == nil {
		bangkok, err := time.LoadLocation("Asia/Bangkok")
		if err != nil {
			return ByDateResponse{}, fmt.Errorf("invalid timezone")
		}
		location = bangkok
	}

	target, err := ParseDateInLocation(date, location)
	if err != nil {
		return ByDateResponse{}, err
	}

	provider := s.providerName
	if provider == "" {
		provider = "internal"
	}
	cacheKey := CacheKey(provider, location.String(), target.Format("2006-01-02"))
	if s.byDateCache != nil {
		cached, ok, err := s.byDateCache.GetByDate(ctx, cacheKey)
		if err == nil && ok {
			return cached, nil
		}
	}

	result := s.calculator.Calculate(target, location)
	imageURL := ""
	imageAltText := ""
	imageWidth := 0
	imageHeight := 0
	resolvedTimeUTC := ""
	distanceKm := 0.0
	diameterArcsec := 0.0
	posAngle := 0.0
	subSolLon := 0.0
	subSolLat := 0.0
	subEarthLon := 0.0
	subEarthLat := 0.0
	fallbackUsed := false
	imageSource := provider
	actualProvider := provider

	if provider == "nasa_svs" && s.nasaProvider != nil {
		utcTimestamp := target.In(time.UTC).Format("2006-01-02T15:04")
		nasaData, err := s.nasaProvider.GetMoonPhaseData(ctx, utcTimestamp)
		if err != nil {
			fallbackUsed = true
			actualProvider = "internal"
			imageSource = "internal"
		} else {
			imageURL = nasaData.Image.URL
			imageAltText = nasaData.Image.AltText
			imageWidth = nasaData.Image.Width
			imageHeight = nasaData.Image.Height
			resolvedTimeUTC = nasaData.Time
			distanceKm = nasaData.Distance
			diameterArcsec = nasaData.Diameter
			posAngle = nasaData.PosAngle
			subSolLon = nasaData.SubSolLon
			subSolLat = nasaData.SubSolLat
			subEarthLon = nasaData.SubEarthLon
			subEarthLat = nasaData.SubEarthLat
			result.Illumination = nasaData.Phase
			result.MoonAge = nasaData.Age
			result.CalculationMethodVersion = NASASVSCalculationMethodVersion
		}
	} else if provider == "astronomyapi" && s.imageProvider != nil {
		imageURL, err = s.imageProvider.MoonPhaseImage(ctx, result.TargetDate)
		if err != nil {
			fallbackUsed = true
			imageURL = ""
		} else {
			result.CalculationMethodVersion = AstronomyAPICalculationMethodVersion
		}
	} else {
		fallbackUsed = provider != "internal"
		imageSource = "internal"
		actualProvider = "internal"
	}

	response := normalizeByDate(result, imageURL, imageAltText, imageWidth, imageHeight, resolvedTimeUTC, distanceKm, diameterArcsec, posAngle, subSolLon, subSolLat, subEarthLon, subEarthLat, imageSource, actualProvider, fallbackUsed)
	if s.byDateCache != nil {
		_ = s.byDateCache.SetByDate(ctx, cacheKey, response, s.cacheTTL)
	}
	return response, nil
}

func normalizeByDate(result PhaseResult, imageURL string, imageAltText string, imageWidth int, imageHeight int, resolvedTimeUTC string, distanceKm float64, diameterArcsec float64, posAngle float64, subSolLon float64, subSolLat float64, subEarthLon float64, subEarthLat float64, imageSource string, provider string, fallbackUsed bool) ByDateResponse {
	name := "Internal Moon Calculation"
	credit := "Moodora Internal"
	apiName := "internal"
	if provider == "nasa_svs" {
		name = "NASA Scientific Visualization Studio"
		credit = "NASA Scientific Visualization Studio"
		apiName = "NASA SVS Dial-A-Moon"
	} else if provider == "astronomyapi" {
		name = "AstronomyAPI Studio Moon Phase"
		credit = "AstronomyAPI"
		apiName = "AstronomyAPI Studio"
	}

	return ByDateResponse{
		TargetDate:               result.TargetDate,
		Timezone:                 result.Timezone,
		MoonPhase:                result.MoonPhase,
		MoonPhaseNameTh:          PhaseNameTh(result.MoonPhase),
		MoonPhaseNameEn:          PhaseNameEn(result.MoonPhase),
		Illumination:             result.Illumination,
		MoonAge:                  result.MoonAge,
		ImageURL:                 imageURL,
		ImageAltText:             imageAltText,
		ImageWidth:               imageWidth,
		ImageHeight:              imageHeight,
		Interpretation:           BuildThaiInterpretation(result.MoonPhase),
		CalculationMethodVersion: result.CalculationMethodVersion,
		ResolvedTimeUTC:          resolvedTimeUTC,
		DistanceKm:               distanceKm,
		DiameterArcsec:           diameterArcsec,
		PosAngle:                 posAngle,
		SubSolarLon:              subSolLon,
		SubSolarLat:              subSolLat,
		SubEarthLon:              subEarthLon,
		SubEarthLat:              subEarthLat,
		Source: ByDateSource{
			Provider:     provider,
			Name:         name,
			FallbackUsed: fallbackUsed,
			API:          apiName,
			Credit:       credit,
		},
	}
}
