package hello

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

type locations struct {
	Id        int      `json:"id"`
	Locations []string `json:"locations"`
}

type locationResponse struct {
	Index []locations `json:"index"`
}

func Locations() locationResponse {

	var a locationResponse
	url := "https://groupietrackers.herokuapp.com/api/locations"

	test, err := http.Get(url)

	if err != nil {

		fmt.Print("eroor")

	}
	defer test.Body.Close()

	if test.StatusCode != http.StatusOK {
		log.Fatalf("Unexpected status code: %d", test.StatusCode)
	}

	body, err := ioutil.ReadAll(test.Body)

	e := json.Unmarshal(body, &a)
	if e != nil {
		fmt.Println("here")
		fmt.Println("eroor")

	}

	return a
}
