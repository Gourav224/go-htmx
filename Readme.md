# Go + HTMX Films Manager

A small Go and HTMX demo app for adding films to a page without a full page reload.

## What It Does

- Serves a simple films page from Go
- Renders HTML with Go templates
- Uses HTMX to submit the add-film form
- Appends each new film to the list dynamically
- Uses Tailwind from the browser CDN for quick styling

## Project Structure

```text
.
├── go.mod
├── main.go
└── index.html
```

## Run Locally

```sh
go run main.go
```

Then open:

```text
http://localhost:8000
```

## Routes

- `GET /` renders the home page.
- `POST /add-film/` returns one film list item for HTMX to append.

## Notes

This is intentionally minimal. The film data is kept in memory, so new films are not saved after the server restarts.
