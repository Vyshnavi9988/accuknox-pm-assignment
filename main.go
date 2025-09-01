package main

import (
    "fmt"
    "net/http"
    "time"
)

func handler(w http.ResponseWriter, r *http.Request) {
    now := time.Now().UTC().Format(time.RFC3339)
    fmt.Fprintf(w, "Current date & time (UTC): %s\n", now)
}

func main() {
    http.HandleFunc("/", handler)
    _ = http.ListenAndServe(":8080", nil)
}
