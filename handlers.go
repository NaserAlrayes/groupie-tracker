package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		showError(w, http.StatusNotFound, "Page not found")
		return
	}
	if r.Method != http.MethodGet {
		showError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	list, err := getArtists()
	if err != nil {
		log.Println(err)
		showError(w, http.StatusInternalServerError, "Could not load the artists. Try again later.")
		return
	}
	render(w, http.StatusOK, "index.html", list)
}

func artistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		showError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/artist/"))
	if err != nil {
		showError(w, http.StatusBadRequest, "Invalid artist ID")
		return
	}

	artist, found, err := findArtist(id)
	if err != nil {
		log.Println(err)
		showError(w, http.StatusInternalServerError, "Could not load the artist. Try again later.")
		return
	}
	if !found {
		showError(w, http.StatusNotFound, "Artist not found")
		return
	}
	render(w, http.StatusOK, "artist.html", artist)
}

type Suggestion struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Type string `json:"type"`
}

// searchHandler is called by the browser while the user types.
// It returns matching suggestions as JSON.
func searchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	list, err := getArtists()
	if err != nil {
		log.Println(err)
		http.Error(w, "Could not load the artists", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(search(list, r.URL.Query().Get("q")))
}

// search returns up to 10 suggestions matching the query.
func search(list []Artist, query string) []Suggestion {
	results := []Suggestion{}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return results
	}

	for _, a := range list {
		add := func(text, kind string) {
			if len(results) < 10 && strings.Contains(strings.ToLower(text), q) {
				results = append(results, Suggestion{ID: a.ID, Text: text, Type: kind})
			}
		}
		add(a.Name, "artist/band")
		for _, m := range a.Members {
			add(m, "member of "+a.Name)
		}
		for _, c := range a.Concerts {
			add(c.Location, "location of "+a.Name)
		}
		add(a.FirstAlbum, "first album of "+a.Name)
		add(strconv.Itoa(a.CreationDate), "creation date of "+a.Name)
	}
	return results
}

// staticHandler serves CSS and JS files, but not folder listings.
func staticHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/static/")
	info, err := os.Stat("static/" + path)
	if path == "" || strings.Contains(path, "..") || err != nil || info.IsDir() {
		showError(w, http.StatusNotFound, "File not found")
		return
	}
	http.ServeFile(w, r, "static/"+path)
}

func showError(w http.ResponseWriter, status int, message string) {
	render(w, status, "error.html", struct {
		Code    int
		Message string
	}{status, message})
}

// render writes the page to a buffer first, so a template error
// never sends a half-finished page.
func render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		log.Println(err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}
