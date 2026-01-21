package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintln(w, `
		<!DOCTYPE html>
		<html lang="en">
		<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, inital-scale=1.0">
		<title>HTMX Demo</title>
		<script src="https://unpkg.com/htmx.org"></script>
		</head>
		<body>
		<h1>HTMX Demo</h1>
		<div id="content">
		<p>Click the button to fetch updated content!</p>
		</div>
		<button hx-get="/update" hx-target="#content" hx-swap="innerHTML">
		Get Updated Content
		</button>
		</body>
		</html>
		`)
	})
	http.HandleFunc("/update", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintln(w, `<p>Content updated at: `+r.RemoteAddr+`</p>`)
	})
	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
