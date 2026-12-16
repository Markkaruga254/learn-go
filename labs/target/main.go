// Deliberately vulnerable practice API. Listens on localhost only.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func main() {
	users := map[string]string{"alice-token": "1", "bob-token": "2"}
	notes := map[string]string{"1": "alice's private note", "2": "bob's private note"}

	// Bug on purpose: any logged-in user can read any note (IDOR).
	http.HandleFunc("/notes/", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if users[token] == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		note, ok := notes[strings.TrimPrefix(r.URL.Path, "/notes/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"note": note})
	})

	log.Println("lab target on http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
