package main

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/joho/godotenv"
)

const cookieFile = "internal/storage/cookies.json"

func main() {
	_ = godotenv.Load()

	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		log.Fatal("LINKEDIN_EMAIL or LINKEDIN_PASSWORD not set")
	}

	log.Println("Launching browser...")

	u := launcher.New().
		Leakless(false). // avoids Windows Defender issue
		Headless(false).
		MustLaunch()

	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage()
	page.MustWaitLoad()

	// Load cookies if available
	if loadCookies(page) {
		log.Println("Cookies loaded, refreshing session...")
		page.MustNavigate("https://www.linkedin.com/feed/")
		page.MustWaitLoad()
		time.Sleep(3 * time.Second)
	}

	// Login if required
	if !isLoggedIn(page) {
		log.Println("Not logged in, logging in...")

		page.MustNavigate("https://www.linkedin.com/login")
		page.MustWaitLoad()

		// Username (sometimes hidden on "Welcome back")
		if el, err := page.Timeout(3 * time.Second).Element("#username"); err == nil {
			el.MustClick()
			time.Sleep(time.Second)
			el.MustSelectAllText().MustInput(email)
			time.Sleep(2 * time.Second)
		}

		// Password
		pass := page.MustElement("#password")
		pass.MustClick()
		time.Sleep(time.Second)
		pass.MustSelectAllText().MustInput(password)
		time.Sleep(2 * time.Second)

		page.MustElement(`button[type="submit"]`).MustClick()
		page.MustWaitLoad()
		time.Sleep(5 * time.Second)

		log.Println("Login successful, saving cookies...")
		saveCookies(page)
	} else {
		log.Println("Already logged in 🎉")
	}

	// ---------------- SEARCH ----------------

	log.Println("Starting people search...")

	searchURL := "https://www.linkedin.com/search/results/people/?keywords=software%20engineer"

	page = browser.MustPage(searchURL)
	page.MustWaitLoad()
	time.Sleep(6 * time.Second)

	// Re-acquire active page safely
	pages := browser.MustPages()
	page = pages[len(pages)-1]

	anchors := page.MustElements("a")
	seen := make(map[string]bool)

	for _, a := range anchors {
		href, err := a.Attribute("href")
		if err != nil || href == nil {
			continue
		}

		url := *href
		if strings.Contains(url, "/in/") && !seen[url] {
			seen[url] = true
			log.Println("Profile found:", url)
		}
	}

	log.Println("Automation finished successfully")

	select {} // keep browser open
}

// ---------------- HELPERS ----------------

func isLoggedIn(page *rod.Page) bool {
	page.MustNavigate("https://www.linkedin.com/feed/")
	page.MustWaitLoad()
	time.Sleep(2 * time.Second)

	return !strings.Contains(page.MustInfo().URL, "login")
}

func saveCookies(page *rod.Page) {
	cookies := page.MustCookies()

	data, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		log.Println("Cookie marshal failed:", err)
		return
	}

	_ = os.MkdirAll("internal/storage", 0755)
	_ = os.WriteFile(cookieFile, data, 0644)
}

func loadCookies(page *rod.Page) bool {
	data, err := os.ReadFile(cookieFile)
	if err != nil {
		return false
	}

	var cookies []*proto.NetworkCookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return false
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
	return true
}
