package main

import (
	"fmt"
	hello "hello/backend"
	"net/http"
)

func main() {

	http.HandleFunc("/", hello.Asdf)
	http.HandleFunc("/details",hello.Card)
	http.Handle("/frontend/",
		http.FileServer(http.Dir(".")))
	
	fmt.Println("http://localhost:8089/")
	err := http.ListenAndServe(":8089", nil)
	if err != nil {
		fmt.Println("error starting the server")
	} 
}
