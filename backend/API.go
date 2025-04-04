package hello

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

func Artist() []artist {
	var a []artist
	url := "https://groupietrackers.herokuapp.com/api/artists"

	test, err := http.Get(url)
	if err != nil {
		log.Println("Error fetching data:", err)
		return nil
	}
	defer test.Body.Close()

	if test.StatusCode != http.StatusOK {
		log.Printf("Unexpected status code: %d\n", test.StatusCode)
		return nil
	}

	body, err := ioutil.ReadAll(test.Body)
	if err != nil {
		log.Println("Error reading response body:", err)
		return nil
	}

	err = json.Unmarshal(body, &a)
	if err != nil {
		log.Println("Error parsing JSON:", err)
		return nil
	}

	return a
}


func Dates() dateshrar {
	var a dateshrar
	url := "https://groupietrackers.herokuapp.com/api/dates"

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
		fmt.Println("eroor")

	}

	return a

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

func Relation() relation {

	var a relation
	url := "https://groupietrackers.herokuapp.com/api/relation"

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
