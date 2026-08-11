package main

import (
	"log"
	"net/http"
)

func rootHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("This is a demo repository."))
}

func main() {
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/info", infoHandler)

	log.Println("server listening on :8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
