package hello

import (
	"encoding/json"
	"net/http"
	"strings"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		return
	}
	query = strings.ToLower(query)
	artists := Artist()
	locations := Locations().Index
	var results []SearchResult
	for _, artist := range artists {
		if strings.Contains(strings.ToLower(artist.Name), query) {
			results = append(results, SearchResult{Id: artist.Id, Type: "artist/band", Value: artist.Name})
		}
		for _, member := range artist.Members {
			if strings.Contains(strings.ToLower(member), query) {
				results = append(results, SearchResult{Id: artist.Id, Type: "memeber", Value: member})
			}
		}
		for _, location := range locations {
			for i := 0; i < len(location.Locations); i++ {
				if strings.Contains(strings.ToLower(location.Locations[i]), query) {
					results = append(results, SearchResult{Id: location.Id, Type: "location", Value: location.Locations[i]})
				}
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}