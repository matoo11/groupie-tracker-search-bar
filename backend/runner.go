package hello

import (
	"net/http"
	"text/template"
)

type datas struct {
	Artist    artist
	Relation  relatio
	Locations locations
	Dates     dates
}

type errorPage struct {
	ErrorMessage string
}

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

	b := false
	index := 0

	for i, f := range art {
		if f.Name == idn {
			b = true
			index = i
			break
		}
	}

	if !b {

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
			return
		}

		return
	}

	tmpl, err := template.ParseFiles("../groupie-tracker-search/frontend/template/content.html")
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

	data := datas{Artist: art[index], Relation: relat[index], Dates: datee[index], Locations: location[index]}

	err = tmpl.Execute(w, data)
	if err != nil {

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

}
