package main

import (
    "encoding/json"
    "math/rand"
    "net/http"
    "time"
)

func randHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    rand.Seed(time.Now().UnixNano())
    json.NewEncoder(w).Encode(map[string]interface{}{
        "program": "rand-api",
        "value": rand.Intn(1000000),
        "ts": time.Now().Format(time.RFC3339),
    })
}

func home(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("rand-api (Go). Endpoint: /rand"))
}

func main() {
    http.HandleFunc("/", home)
    http.HandleFunc("/rand", randHandler)
    http.ListenAndServe(":8081", nil)
}