package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

var (
	geoCache sync.Map
	geoGroup singleflight.Group
)

type ipApiResponse struct {
	Status      string `json:"status"`
	CountryCode string `json:"countryCode"`
}

// GetCountryFromIP resolves an IP address to a Country Code (e.g. "US").
// It uses an L1 sync.Map cache and singleflight to prevent thundering herds.
func GetCountryFromIP(ip string) string {
	if ip == "" || ip == "127.0.0.1" || ip == "::1" {
		return ""
	}

	// 1. Check L1 Cache
	if val, ok := geoCache.Load(ip); ok {
		return val.(string)
	}

	// 2. Use Singleflight to ensure only 1 API call per IP
	v, err, _ := geoGroup.Do(ip, func() (interface{}, error) {
		// Just in case it was written to cache while we were waiting for singleflight
		if val, ok := geoCache.Load(ip); ok {
			return val, nil
		}

		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get(fmt.Sprintf("http://ip-api.com/json/%s?fields=status,countryCode", ip))
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("ip-api returned status %d", resp.StatusCode)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}

		var apiResp ipApiResponse
		if err := json.Unmarshal(body, &apiResp); err != nil {
			return "", err
		}

		if apiResp.Status != "success" {
			return "", fmt.Errorf("ip-api returned fail status")
		}

		// Store in L1 Cache
		geoCache.Store(ip, apiResp.CountryCode)
		return apiResp.CountryCode, nil
	})

	if err != nil {
		// Optionally log error here, return empty string on failure
		return ""
	}

	return v.(string)
}
