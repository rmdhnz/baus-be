package googlemaps

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

// TravelDistance hasil akhir dari API
type TravelDistance struct {
	DistanceText   string `json:"distance_text"`
	DistanceMeters int    `json:"distance_meters"`
	DurationText   string `json:"duration_text"`
	DurationSecs   int    `json:"duration_seconds"`
}

// DistanceMatrixResponse mapping dari API Google
type DistanceMatrixResponse struct {
	Status string `json:"status"`
	Rows   []struct {
		Elements []struct {
			Status   string `json:"status"`
			Distance struct {
				Text  string `json:"text"`
				Value int    `json:"value"`
			} `json:"distance"`
			Duration struct {
				Text  string `json:"text"`
				Value int    `json:"value"`
			} `json:"duration"`
		} `json:"elements"`
	} `json:"rows"`
}

// GetTravelDistance memanggil Google Distance Matrix
func GetTravelDistance(originLat, originLon, destLat, destLon float64, mode string) TravelDistance {
	if mode == "" {
		mode = "driving"
	}

	apiKey := os.Getenv("GOOGLE_MAPS_API_KEY")
	if apiKey == "" {
		return defaultDistance()
	}

	baseURL := "https://maps.googleapis.com/maps/api/distancematrix/json"

	params := url.Values{}
	params.Set("origins", fmt.Sprintf("%f,%f", originLat, originLon))
	params.Set("destinations", fmt.Sprintf("%f,%f", destLat, destLon))
	params.Set("mode", mode)
	params.Set("units", "metric")
	params.Set("key", apiKey)

	resp, err := http.Get(fmt.Sprintf("%s?%s", baseURL, params.Encode()))
	if err != nil {
		return defaultDistance()
	}
	defer resp.Body.Close()

	var data DistanceMatrixResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return defaultDistance()
	}

	if data.Status != "OK" || len(data.Rows) == 0 || len(data.Rows[0].Elements) == 0 {
		return defaultDistance()
	}

	element := data.Rows[0].Elements[0]
	if element.Status != "OK" {
		return defaultDistance()
	}

	return TravelDistance{
		DistanceText:   element.Distance.Text,
		DistanceMeters: element.Distance.Value,
		DurationText:   element.Duration.Text,
		DurationSecs:   element.Duration.Value,
	}
}

func defaultDistance() TravelDistance {
	return TravelDistance{
		DistanceText:   "0 km",
		DistanceMeters: 0,
		DurationText:   "0 mins",
		DurationSecs:   0,
	}
}
