package moon

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Service struct {
	repo          *Repository
	location      *time.Location
	calculator    Calculator
	now           func() time.Time
	providerName  string
	imageProvider ImageProvider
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

func (s *Service) ConfigureByDate(providerName string, imageProvider ImageProvider, cache ByDateCache, cacheTTL time.Duration) {
	providerName = strings.ToLower(strings.TrimSpace(providerName))
	if providerName == "" {
		providerName = "internal"
	}
	s.providerName = providerName
	s.imageProvider = imageProvider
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
	fallbackUsed := false
	imageSource := provider

	if provider == "astronomyapi" && s.imageProvider != nil {
		imageURL, err = s.imageProvider.MoonPhaseImage(ctx, result.TargetDate)
		if err != nil {
			fallbackUsed = true
			imageURL = ""
		}
	} else {
		fallbackUsed = provider != "internal"
		imageSource = "internal"
	}

	response := normalizeByDate(result, imageURL, imageSource, fallbackUsed)
	if s.byDateCache != nil {
		_ = s.byDateCache.SetByDate(ctx, cacheKey, response, s.cacheTTL)
	}
	return response, nil
}

func normalizeByDate(result PhaseResult, imageURL string, imageSource string, fallbackUsed bool) ByDateResponse {
	return ByDateResponse{
		TargetDate:               result.TargetDate,
		Timezone:                 result.Timezone,
		MoonPhase:                result.MoonPhase,
		MoonPhaseNameTh:          PhaseNameTh(result.MoonPhase),
		MoonPhaseNameEn:          PhaseNameEn(result.MoonPhase),
		Illumination:             result.Illumination,
		MoonAge:                  result.MoonAge,
		ImageURL:                 imageURL,
		ImageSource:              imageSource,
		Interpretation:           BuildThaiInterpretation(result.MoonPhase),
		CalculationMethodVersion: AstronomyAPICalculationMethodVersion,
		Source: ByDateSource{
			Provider:     "astronomyapi",
			Name:         "AstronomyAPI Studio Moon Phase",
			FallbackUsed: fallbackUsed,
		},
	}
}
