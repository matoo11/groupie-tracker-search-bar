package hello

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

type dates struct {
	Id    int      `json:"id"`
	Dates []string `json:"dates"`
}

type dateshrar struct {
	Index []dates `json:"index"`
}

func Dates() dateshrar  {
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
