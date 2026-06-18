package moon

import "time"

const CalculationMethodVersion = "moon_phase_v1"
const AstronomyAPICalculationMethodVersion = "astronomyapi_studio_moon_phase_v1"

type PhaseResult struct {
	TargetDate               string  `json:"targetDate"`
	Timezone                 string  `json:"timezone"`
	MoonPhase                string  `json:"moonPhase"`
	Illumination             float64 `json:"illumination"`
	MoonAge                  float64 `json:"moonAge"`
	CalculationMethodVersion string  `json:"calculationMethodVersion"`
}

type Interpretation struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Advice  string `json:"advice"`
}

type Source struct {
	SourceCode string `json:"sourceCode"`
	SourceName string `json:"sourceName"`
	SourceURL  string `json:"sourceUrl"`
}

type ReportResponse struct {
	ID                       string         `json:"id"`
	TargetDate               string         `json:"targetDate"`
	Timezone                 string         `json:"timezone"`
	MoonPhase                string         `json:"moonPhase"`
	Illumination             float64        `json:"illumination"`
	MoonAge                  float64        `json:"moonAge"`
	ImageURL                 *string        `json:"imageUrl"`
	Interpretation           Interpretation `json:"interpretation"`
	CalculationMethodVersion string         `json:"calculationMethodVersion"`
	Source                   Source         `json:"source"`
	CreatedAt                time.Time      `json:"createdAt"`
}

type ByDateResponse struct {
	TargetDate               string       `json:"targetDate"`
	Timezone                 string       `json:"timezone"`
	MoonPhase                string       `json:"moonPhase"`
	MoonPhaseNameTh          string       `json:"moonPhaseNameTh"`
	MoonPhaseNameEn          string       `json:"moonPhaseNameEn"`
	Illumination             float64      `json:"illumination"`
	MoonAge                  float64      `json:"moonAge"`
	ImageURL                 string       `json:"imageUrl"`
	ImageAltText             string       `json:"imageAltText"`
	ImageWidth               int          `json:"imageWidth"`
	ImageHeight              int          `json:"imageHeight"`
	Interpretation           string       `json:"interpretation"`
	CalculationMethodVersion string       `json:"calculationMethodVersion"`
	ResolvedTimeUTC          string       `json:"resolvedTimeUtc"`
	DistanceKm               float64      `json:"distanceKm"`
	DiameterArcsec           float64      `json:"diameterArcsec"`
	PosAngle                 float64      `json:"posAngle"`
	SubSolarLon              float64      `json:"subSolarLon"`
	SubSolarLat              float64      `json:"subSolarLat"`
	SubEarthLon              float64      `json:"subEarthLon"`
	SubEarthLat              float64      `json:"subEarthLat"`
	Source                   ByDateSource `json:"source"`
}

type ByDateSource struct {
	Provider     string `json:"provider"`
	Name         string `json:"name"`
	FallbackUsed bool   `json:"fallbackUsed"`
	API          string `json:"api"`
	Credit       string `json:"credit"`
}

type BirthdayRequest struct {
	BirthDate string `json:"birthDate"`
	Timezone  string `json:"timezone"`
}

type APOD struct {
	Date        string `json:"date"`
	Title       string `json:"title"`
	Explanation string `json:"explanation"`
	URL         string `json:"url"`
	MediaType   string `json:"mediaType"`
}

const NASASVSCalculationMethodVersion = "nasa_svs_dialamoon_v1"

type NASASVSPhaseData struct {
	Image       NASASVSImage `json:"image"`
	Time        string       `json:"time"`
	Phase       float64      `json:"phase"`
	Obscuration float64      `json:"obscuration"`
	Age         float64      `json:"age"`
	Diameter    float64      `json:"diameter"`
	Distance    float64      `json:"distance"`
	PosAngle    float64      `json:"posangle"`
	SubSolLon   float64      `json:"subsolar_lon"`
	SubSolLat   float64      `json:"subsolar_lat"`
	SubEarthLon float64      `json:"subearth_lon"`
	SubEarthLat float64      `json:"subearth_lat"`
}

type NASASVSImage struct {
	ID        int    `json:"id"`
	URL       string `json:"url"`
	Filename  string `json:"filename"`
	MediaType string `json:"media_type"`
	AltText   string `json:"alt_text"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Pixels    int    `json:"pixels"`
}
