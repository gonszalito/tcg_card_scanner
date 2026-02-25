package main

import (
	"encoding/json"
	"fmt"
	"image"
	"log"
	"net/http"
)

type identifyResponse struct {
	HashHex string `json:"hashHex"`
}

func main() {
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	http.HandleFunc("/identify", identifyHandler)

	fmt.Println("vision-service listening on :4000")
	if err := http.ListenAndServe(":4000", nil); err != nil {
		log.Fatalf("listen: %v", err)
	}
}

func identifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(16 << 20); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "missing image file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	src, _, err := image.Decode(file)
	if err != nil {
		http.Error(w, "unable to decode image", http.StatusBadRequest)
		return
	}

	norm := normalizeImage(src)
	hash := computePHash(norm)

	resp := identifyResponse{
		HashHex: fmt.Sprintf("%016x", hash),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

