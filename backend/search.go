package hello

import (
	"net/http"
	"strconv"
	"strings"
	"text/template"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(strings.Split((r.URL.Query().Get("q")), "-")[0])
	minCareer := r.URL.Query().Get("minCareer")
	maxCareer := r.URL.Query().Get("maxCareer")
	minAlbum := r.URL.Query().Get("minAlbum")
	maxAlbum := r.URL.Query().Get("maxAlbum")
	artists := Artist()
	var results []SearchResult
	searched := false
	if query != "" {
		searched = true
		query = strings.ToLower(query)
		locations := Locations().Index
		for _, artist := range artists {
			if strings.Contains(strings.ToLower(artist.Name), query) {
				if CheckYears(artist, maxAlbum, maxCareer, minCareer, minAlbum) {
					results = append(results, SearchResult{Id: artist.Id, Type: "artist/band", Value: artist.Name})
				}
			}
			for _, member := range artist.Members {
				if strings.Contains(strings.ToLower(member), query) {
					if CheckYears(artist, maxAlbum, maxCareer, minCareer, minAlbum) {
						results = append(results, SearchResult{Id: artist.Id, Type: "member", Value: member})
					}
				}
			}
			for _, location := range locations {
				for i := 0; i < len(location.Locations); i++ {
					if strings.Contains(strings.ToLower(location.Locations[i]), query) {
						if CheckYears(artist, maxAlbum, maxCareer, minCareer, minAlbum) {
							results = append(results, SearchResult{Id: location.Id, Type: "location", Value: location.Locations[i]})
						}
					}
				}
			}
		}
	} 
	if maxAlbum != "" || maxCareer != "" || minCareer != "" || minAlbum != "" {
		searched = true
		results = MatchYears(maxAlbum, maxCareer, minCareer, minAlbum, artists)
	}

	// If search is empty or no results, show all artists (Suggestions empty, Searched false)
	if query == "" && len(results) <= 0 {
		searched = false
		results = nil
	}
	loc := Locations().Index

	data := PageData{
		Artists:     artists,
		Locations:	 loc,
		Suggestions: results,
		Searched:    searched,
	}
	tmpl := template.Must(template.New("").Funcs(template.FuncMap{
		"artistInSuggestions": artistInSuggestions,
	}).ParseFiles("frontend/template/index.html"))
	tmpl.ExecuteTemplate(w, "index.html", data)
}

func CheckYears(artist artist, maxAlbum, maxCareer, minCareer, minAlbum string) bool { //will check if year is the same as the matched aritist
	if maxAlbum != "" || minAlbum != "" {
		if !(artist.FirstAlbum[6:] <= maxAlbum && artist.FirstAlbum[6:] >= minAlbum) {
			return false
		}
	}
	if maxCareer != "" || minCareer != "" {
		maxC, err := strconv.Atoi(maxCareer)
		if err != nil {
			maxC = 9999
		}
		minC, err := strconv.Atoi(minCareer)
		if err != nil {
			minC = 0
		}
		if !(artist.Creationdate <= maxC && artist.Creationdate >= minC) {
			return false
		}
	}
	return true
}

func MatchYears(maxAlbum, maxCareer, minCareer, minAlbum string, artists []artist) []SearchResult { //matches artists with the same year range
	var results []SearchResult

	if maxAlbum != "" || minAlbum != "" {
		for _, artist := range artists {
			if artist.FirstAlbum[6:] <= maxAlbum && artist.FirstAlbum[6:] >= minAlbum {
				results = append(results, SearchResult{Id: artist.Id, Type: artist.Name+" - First Album", Value: artist.FirstAlbum})
			}
		}
	}
	if maxCareer != "" || minCareer != "" {
		maxC, err := strconv.Atoi(maxCareer)
		if err != nil {
			maxC = 9999
		}
		minC, err := strconv.Atoi(minCareer)
		if err != nil {
			minC = 0
		}

		for _, artist := range artists {
			if (artist.Creationdate <= maxC && artist.Creationdate >= minC) {
				creationDate := strconv.Itoa(artist.Creationdate)
				results = append(results, SearchResult{Id: artist.Id, Type: artist.Name+" - Creation Date", Value: creationDate})
			}
		}
	}
	return results
}