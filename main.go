package main

import (
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net/http"

	"json-comparer/compare"
)

//go:embed static
var staticFiles embed.FS

func main() {
	port := flag.String("port", "5060", "port to listen on")
	flag.Parse()

	http.HandleFunc("/compare", handleCompare)

	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/", http.FileServer(http.FS(sub)))

	log.Printf("listening on :%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}

// handleCompare accepts POST requests with {"a":"...","b":"..."} bodies,
// runs the comparison engine, and returns a JSON diff array.
func handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	diffs, err := compare.CompareJSON(body.A, body.B)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Guarantee [] instead of null when there are no differences.
	if diffs == nil {
		diffs = []compare.DiffEntry{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(diffs)
}

// writeError sends a JSON {"error":"..."} response with the given status code.
func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
