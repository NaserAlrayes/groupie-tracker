# groupie-tracker

A website in Go that shows bands and artists from the [Groupie Trackers API](https://groupietrackers.herokuapp.com/api).

## Run

```bash
go run .
```

Open http://localhost:8080

## Test

```bash
go test
```

## Features

- Home page with all artists
- Artist page with members, creation date, first album and a table of concerts
- The image of Mamonas Assassinas is hidden and replaced by a black box (the list is in `censoredArtists` in `api.go`)
- Error pages for 400, 404, 405 and 500

## Files

- `main.go` starts the server
- `api.go` gets the data from the API and keeps it in memory
- `handlers.go` handles the pages and the errors
- `templates/` HTML pages
- `static/` CSS and JavaScript
