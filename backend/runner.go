package hello

import (
	"net/http"
	"strings"
	"text/template"
)

func Asdf(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		m := errorPage{ErrorMessage: "Error 404"}
		etmpl, errrr := template.ParseFiles("../groupie-tracker-search/frontend/template/error.html")
		if errrr != nil {

			http.Error(w, "Error 500", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		errr := etmpl.Execute(w, m)
		if errr != nil {

			http.Error(w, "Error 500", http.StatusInternalServerError)
		}
		return
	}

	art := Artist()

	tmpl, err := template.ParseFiles("../groupie-tracker-search/frontend/template/index.html")
	if err != nil {
		etmpl, errrr := template.ParseFiles("../groupie-tracker-search/frontend/template/error.html")
		if errrr != nil {

			http.Error(w, "Error 500", http.StatusInternalServerError)
			return
		}
		m := errorPage{ErrorMessage: "Error 500"}
		w.WriteHeader(http.StatusInternalServerError)
		errr := etmpl.Execute(w, m)

		if errr != nil {

			http.Error(w, "Error 500", http.StatusInternalServerError)
		}

		return
	}

	err = tmpl.Execute(w, art)
	if err != nil {
		m := errorPage{ErrorMessage: "Error 500"}
		etmpl, errrr := template.ParseFiles("../groupie-tracker-search/frontend/template/error.html")
		if errrr != nil {

			http.Error(w, "Error 500", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		errr := etmpl.Execute(w, m)
		if errr != nil {

			http.Error(w, "Error 500", http.StatusInternalServerError)
		}
		return
	}

}

func Card(w http.ResponseWriter, r *http.Request) {
		idn := r.URL.Query().Get("content")
		art := Artist()
		location := Locations().Index
		datee := Dates().Index
		relat := Relation().Index

	index := -1
	for i, f := range art {
		if strings.EqualFold(f.Name, idn) {
			index = i
			break
		}
	}

	if index == -1 {
		renderError(w, "Error 404", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("../groupie-tracker-search/frontend/template/content.html")
	if err != nil {
		renderError(w, "Error 500", http.StatusInternalServerError)
		return
	}

	data := datas{
		Artist:    art[index],
		Relation:  relat[index],
		Dates:     datee[index],
		Locations: location[index],
	}

	if err := tmpl.Execute(w, data); err != nil {
		renderError(w, "Error 500", http.StatusInternalServerError)
	}
}

func renderError(w http.ResponseWriter, message string, status int) {
	w.WriteHeader(status)
	m := errorPage{ErrorMessage: message}

	etmpl, err := template.ParseFiles("../groupie-tracker-search/frontend/template/error.html")
	if err != nil {
		http.Error(w, "Error 500", http.StatusInternalServerError)
		return
	}
	etmpl.Execute(w, m)
}
