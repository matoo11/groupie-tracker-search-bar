package hello

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

type artist struct {
	Id           int      `json:"id"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	Creationdate int      `json:"creationDate"`
	Image        string   `json:"image"`
	FirstAlbum   string   `json:"firstAlbum"`
}

func Artist() []artist {
	var a []artist
	url := "https://groupietrackers.herokuapp.com/api/artists"

	test, err := http.Get(url)

	if err != nil {
		fmt.Print("Error")

	}
	defer test.Body.Close()

	if test.StatusCode != http.StatusOK {
		log.Fatalf("Unexpected status code: %d", test.StatusCode)
	}

	body, err := ioutil.ReadAll(test.Body)

	e := json.Unmarshal(body, &a)
	if e != nil {
		fmt.Println("Error")

	}
	return a
}
