package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

const apiURL = "https://groupietrackers.herokuapp.com/api"

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Concerts     []Concert
	Censored     bool // true if the image should be hidden
}

type Concert struct {
	Location string
	Dates    []string
}

// relation is the shape of the /relation endpoint, which links
// every location of an artist to its concert dates.
type relation struct {
	Index []struct {
		ID             int                 `json:"id"`
		DatesLocations map[string][]string `json:"datesLocations"`
	} `json:"index"`
}

var (
	client  = &http.Client{Timeout: 10 * time.Second}
	mu      sync.Mutex
	artists []Artist // cached after the first successful load
)

// getArtists returns the cached artists, loading them from the API if needed.
func getArtists() ([]Artist, error) {
	mu.Lock()
	defer mu.Unlock()

	if artists != nil {
		return artists, nil
	}
	list, err := loadArtists()
	if err != nil {
		return nil, err
	}
	artists = list
	return artists, nil
}

// findArtist returns the artist with the given id.
func findArtist(id int) (Artist, bool, error) {
	list, err := getArtists()
	if err != nil {
		return Artist{}, false, err
	}
	for _, a := range list {
		if a.ID == id {
			return a, true, nil
		}
	}
	return Artist{}, false, nil
}

func loadArtists() ([]Artist, error) {
	var list []Artist
	if err := fetchJSON(apiURL+"/artists", &list); err != nil {
		return nil, err
	}

	var rel relation
	if err := fetchJSON(apiURL+"/relation", &rel); err != nil {
		return nil, err
	}

	concerts := make(map[int][]Concert)
	for _, r := range rel.Index {
		for location, dates := range r.DatesLocations {
			c := Concert{Location: formatLocation(location)}
			for _, d := range dates {
				c.Dates = append(c.Dates, strings.TrimPrefix(d, "*"))
			}
			concerts[r.ID] = append(concerts[r.ID], c)
		}
	}

	for i := range list {
		c := concerts[list[i].ID]
		sort.Slice(c, func(a, b int) bool { return c[a].Location < c[b].Location })
		list[i].Concerts = c
		list[i].Censored = isCensored(list[i].Name)
	}
	return list, nil
}

func fetchJSON(url string, target any) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned status %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

// censoredArtists lists artists whose image is not shown on the site.
var censoredArtists = []string{"Mamonas Assassinas"}

func isCensored(name string) bool {
	for _, c := range censoredArtists {
		if strings.EqualFold(strings.TrimSpace(name), c) {
			return true
		}
	}
	return false
}

// formatLocation turns "los_angeles-usa" into "Los Angeles, USA".
func formatLocation(raw string) string {
	parts := strings.Split(raw, "-")
	for i, part := range parts {
		words := strings.Fields(strings.ReplaceAll(part, "_", " "))
		for j, w := range words {
			if w == "usa" || w == "uk" {
				words[j] = strings.ToUpper(w)
			} else {
				words[j] = strings.ToUpper(w[:1]) + w[1:]
			}
		}
		parts[i] = strings.Join(words, " ")
	}
	return strings.Join(parts, ", ")
}
