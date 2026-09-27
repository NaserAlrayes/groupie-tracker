package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Use fake data so the tests don't need the real API.
func init() {
	artists = []Artist{{
		ID:           1,
		Name:         "Queen",
		Image:        "queen.jpeg",
		Members:      []string{"Freddie Mercury", "Brian May"},
		CreationDate: 1970,
		FirstAlbum:   "14-12-1973",
		Concerts:     []Concert{{Location: "London, UK", Dates: []string{"10-05-2020"}}},
	}, {
		ID:           21,
		Name:         "Mamonas Assassinas",
		Image:        "mamonasassassinas.jpeg",
		Members:      []string{"Dinho"},
		CreationDate: 1995,
		FirstAlbum:   "23-06-1995",
		Censored:     true,
	}}
}

func TestFormatLocation(t *testing.T) {
	tests := map[string]string{
		"los_angeles-usa": "Los Angeles, USA",
		"london-uk":       "London, UK",
		"osaka-japan":     "Osaka, Japan",
	}
	for input, want := range tests {
		if got := formatLocation(input); got != want {
			t.Errorf("formatLocation(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestSearch(t *testing.T) {
	tests := []struct {
		query    string
		wantType string
	}{
		{"queen", "artist/band"},
		{"FREDDIE", "member of Queen"},
		{"london", "location of Queen"},
		{"1973", "first album of Queen"},
		{"1970", "creation date of Queen"},
	}
	for _, tt := range tests {
		results := search(artists, tt.query)
		if len(results) != 1 || results[0].Type != tt.wantType {
			t.Errorf("search(%q) = %+v, want one result of type %q", tt.query, results, tt.wantType)
		}
	}

	if results := search(artists, "  "); len(results) != 0 {
		t.Errorf("empty search should return nothing, got %+v", results)
	}
}

func TestHandlers(t *testing.T) {
	tests := []struct {
		handler http.HandlerFunc
		method  string
		path    string
		status  int
	}{
		{homeHandler, "GET", "/", 200},
		{homeHandler, "GET", "/nothing-here", 404},
		{homeHandler, "POST", "/", 405},
		{artistHandler, "GET", "/artist/1", 200},
		{artistHandler, "GET", "/artist/abc", 400},
		{artistHandler, "GET", "/artist/999", 404},
		{artistHandler, "POST", "/artist/1", 405},
		{searchHandler, "GET", "/api/search?q=queen", 200},
		{searchHandler, "POST", "/api/search?q=queen", 405},
		{staticHandler, "GET", "/static/style.css", 200},
		{staticHandler, "GET", "/static/", 404},
		{staticHandler, "GET", "/static/missing.css", 404},
	}

	for _, tt := range tests {
		rec := httptest.NewRecorder()
		tt.handler(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.status {
			t.Errorf("%s %s: got status %d, want %d", tt.method, tt.path, rec.Code, tt.status)
		}
	}
}

func TestArtistPageShowsConcerts(t *testing.T) {
	rec := httptest.NewRecorder()
	artistHandler(rec, httptest.NewRequest("GET", "/artist/1", nil))
	if !strings.Contains(rec.Body.String(), "London, UK") {
		t.Error("artist page should list the concert in London, UK")
	}
}

func TestIsCensored(t *testing.T) {
	if !isCensored("Mamonas Assassinas") || !isCensored("mamonas assassinas ") {
		t.Error("Mamonas Assassinas should be censored")
	}
	if isCensored("Queen") {
		t.Error("Queen should not be censored")
	}
}

func TestCensoredImageIsNotSent(t *testing.T) {
	for _, path := range []string{"/", "/artist/21"} {
		rec := httptest.NewRecorder()
		if path == "/" {
			homeHandler(rec, httptest.NewRequest("GET", path, nil))
		} else {
			artistHandler(rec, httptest.NewRequest("GET", path, nil))
		}
		body := rec.Body.String()
		if strings.Contains(body, "mamonasassassinas.jpeg") {
			t.Errorf("%s should not include the censored image", path)
		}
		if !strings.Contains(body, "Image hidden") {
			t.Errorf("%s should show the hidden image box", path)
		}
	}
}
