package main

import (
    "fmt"
    "net/http"
    "os"
)

func main() {
    nama := os.Getenv("NAMA")
    if nama == "" {
        nama = "anonymous"
    }

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "welcome %s", nama)
    })

    http.ListenAndServe(":8000", nil)
}