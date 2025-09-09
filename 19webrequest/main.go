package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url string = "https://loc.dev"

func main() {
	fmt.Println("Welcome to web Request in goLang")

	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}

	fmt.Printf("Response is of type: %T\n", response)

	defer response.Body.Close() //It is callers responsibilty to close the server

	databyte, err := ioutil.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	content := string(databyte)
	fmt.Println(content)

}
