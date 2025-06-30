package hello

import (
	"net/http"
	"strings"
	"text/template"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	artists := Artist()
	var results []SearchResult
	searched := false
	if query != "" {
		searched = true
		query = strings.ToLower(query)
		locations := Locations().Index
		for _, artist := range artists {
			if strings.Contains(strings.ToLower(artist.Name), query) {
				results = append(results, SearchResult{Id: artist.Id, Type: "artist/band", Value: artist.Name})
			}
			for _, member := range artist.Members {
				if strings.Contains(strings.ToLower(member), query) {
					results = append(results, SearchResult{Id: artist.Id, Type: "member", Value: member})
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
	}
	// If search is empty or no results, show all artists (Suggestions empty, Searched false)
	if query == "" {
		searched = false
		results = nil
	}
	data := PageData{
		Artists:     artists,
		Suggestions: results,
		Searched:    searched,
	}
	tmpl := template.Must(template.New("").Funcs(template.FuncMap{
		"artistInSuggestions": artistInSuggestions,
	}).ParseFiles("frontend/template/index.html"))
	tmpl.ExecuteTemplate(w, "index.html", data)
}