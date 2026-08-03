package utils

import (
	"sync"
	"testing"
)

func TestGetCountryFromIP_Localhost(t *testing.T) {
	if got := GetCountryFromIP("127.0.0.1"); got != "" {
		t.Errorf("Expected empty string for localhost, got %s", got)
	}
	if got := GetCountryFromIP("::1"); got != "" {
		t.Errorf("Expected empty string for IPv6 localhost, got %s", got)
	}
	if got := GetCountryFromIP(""); got != "" {
		t.Errorf("Expected empty string for empty IP, got %s", got)
	}
}

func TestGetCountryFromIP_CacheAndSingleflight(t *testing.T) {
	testIP := "1.2.3.4"
	expectedCountry := "US"
	geoCache.Store(testIP, expectedCountry)

	if got := GetCountryFromIP(testIP); got != expectedCountry {
		t.Errorf("Expected %s from cache, got %s", expectedCountry, got)
	}

	var wg sync.WaitGroup
	concurrentIP := "8.8.8.8"
	
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			country := GetCountryFromIP(concurrentIP)
			if country != "US" {
				t.Errorf("Expected US for 8.8.8.8, got %s", country)
			}
		}()
	}
	wg.Wait()
}
