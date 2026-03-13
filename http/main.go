package main

import (
	"encoding/json"
	"net/http"
)

type responseMessage struct {
    Message string `json:"message"`
}

func handler(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    if name == "" {
        w.WriteHeader(http.StatusBadRequest)
        w.Header().Set("Content-Type", "application/json")
        return
    }
	
    bytes, _ := json.Marshal(responseMessage{
        Message: "Hello, " + name + "!",
    })

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write(bytes)
}

func main() {
    http.HandleFunc("/hello", handler)
    http.ListenAndServe(":8000", nil)
}