# groupie-tracker

![Go](https://img.shields.io/badge/Go-1.21-00ADD8?logo=go&logoColor=white)
![REST API](https://img.shields.io/badge/REST-API-informational)
![Reboot01](https://img.shields.io/badge/Reboot01-Go%20track-111111)

A website in Go that shows bands and artists, with their members and concert dates, from the [Groupie Trackers API](https://groupietrackers.herokuapp.com/api).

## Run it

```bash
go run .
```

Then open http://localhost:8080

## Features

- **Home page** with every artist and their picture
- **Artist page** with members, creation date, first album and a table of concert locations and dates
- Locations are shown in a readable form (for example `north_carolina-usa` becomes `North Carolina, USA`)
- The data is fetched from the API once and kept in memory, so pages load fast
- Some artist pictures can be hidden and replaced with a black box (the list is `censoredArtists` in `api.go`)
- Error pages for 400, 404, 405 and 500
- Standard library only: `net/http`, `encoding/json` and `html/template`

## Routes

| Route | Method | What it shows |
|---|---|---|
| `/` | GET | All artists |
| `/artist/{id}` | GET | One artist's details |
| `/static/` | GET | CSS |

## How it works

The API has four parts (`artists`, `locations`, `dates` and `relation`). `api.go` downloads the artists and the `relation` data, which links every location to its concert dates, joins them, and keeps the result in memory. `handlers.go` checks the request, picks the data and renders a template.

## Project structure

```
groupie-tracker/
├── main.go         starts the server
├── api.go          gets the data from the API and keeps it in memory
├── handlers.go     pages and error handling
├── templates/      HTML pages
└── static/         CSS
```

## Author

**Naser Alrayes**, built at [Reboot01](https://reboot01.com) in Bahrain, part of the 01 Edu curriculum.

Next: [groupie-tracker-visualizations](https://github.com/NaserAlrayes/groupie-tracker-visualizations) is the redesigned version of this site.
