package iputil

import (
	"encoding/json"
	"net"
	"net/http"
	"sync"
	"time"
)

var (
	cache   = make(map[string]string)
	cacheMu sync.RWMutex
	client  = &http.Client{Timeout: 3 * time.Second}
)

// Lookup returns the geographic location for an IP address.
// Returns "本地" for loopback/private addresses.
// Results are cached in memory.
func Lookup(ipStr string) string {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return ""
	}

	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return "本地"
	}

	// Check cache first
	cacheMu.RLock()
	if loc, ok := cache[ipStr]; ok {
		cacheMu.RUnlock()
		return loc
	}
	cacheMu.RUnlock()

	// Call free ip-api.com
	resp, err := client.Get("http://ip-api.com/json/" + ipStr + "?lang=zh-CN&fields=status,country,regionName,city")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	var result struct {
		Status     string `json:"status"`
		Country    string `json:"country"`
		RegionName string `json:"regionName"`
		City       string `json:"city"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Status != "success" {
		return ""
	}

	loc := result.RegionName
	if result.City != "" && result.City != result.RegionName {
		loc = result.RegionName + " " + result.City
	}

	// Cache the result
	cacheMu.Lock()
	cache[ipStr] = loc
	cacheMu.Unlock()

	return loc
}
