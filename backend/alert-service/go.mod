module github.com/observer/backend/alert-service

go 1.21

replace github.com/observer/backend/shared => ../shared

require (
	github.com/go-chi/chi/v5 v5.0.11
	github.com/mattn/go-sqlite3 v1.14.32
	github.com/rs/zerolog v1.31.0
)

require (
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	golang.org/x/sys v0.15.0 // indirect
)
