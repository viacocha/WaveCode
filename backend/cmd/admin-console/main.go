package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("admin-console ok"))
	})

	log.Println("admin-console listening on :8085")
	log.Fatal(http.ListenAndServe(":8085", nil))
}
