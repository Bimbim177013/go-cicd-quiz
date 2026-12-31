package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// pesan mengembalikan teks sapaan aplikasi.
func pesan() string {
	return "Halo! CI/CD Golang dengan GitHub Actions berhasil."
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, pesan())
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "OK")
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)

	log.Println("Server berjalan di port " + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
