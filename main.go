package main

import (
	"log"
	"net/http"
)

func rootHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func main() {
	http.HandleFunc("/", rootHandler)

	log.Println("server listening on :8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
