package storage

import (
	"encoding/json"
	"os"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

const cookieFile = "internal/storage/cookies.json"

// Save cookies from browser to disk
func SaveCookies(page *rod.Page) {
	cookies := page.MustCookies()

	data, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		return
	}

	_ = os.WriteFile(cookieFile, data, 0644)
}

// Load cookies from disk into browser
func LoadCookies(page *rod.Page) {
	data, err := os.ReadFile(cookieFile)
	if err != nil {
		return
	}

	var cookies []*proto.NetworkCookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return
	}

	var params []*proto.NetworkCookieParam
	for _, c := range cookies {
		params = append(params, &proto.NetworkCookieParam{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  c.Expires,
			HTTPOnly: c.HTTPOnly,
			Secure:   c.Secure,
			SameSite: c.SameSite,
		})
	}

	page.MustSetCookies(params...)
}
