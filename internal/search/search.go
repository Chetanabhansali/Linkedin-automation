package search

import (
	"log"
	"time"

	"github.com/go-rod/rod"
)

func RunPeopleSearch(page *rod.Page, keyword string) {
	log.Println("Searching for:", keyword)

	searchURL := "https://www.linkedin.com/search/results/people/?keywords=" + keyword
	page.MustNavigate(searchURL)
	page.MustWaitLoad()

	time.Sleep(3 * time.Second)

	profiles := page.MustElements(`a.app-aware-link`)

	count := 0
	for _, p := range profiles {
		href, err := p.Attribute("href")
		if err == nil && href != nil && len(*href) > 0 {
			log.Println("Profile:", *href)
			count++
		}
	}

	log.Printf("Found %d profile links\n", count)
}
