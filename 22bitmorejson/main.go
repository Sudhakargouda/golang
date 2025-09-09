package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"`
	Price    int
	Url      string   `json:"website"`
	Password string   `json:"-"`
	Tags     []string `json:"tags,omitempty"`
}

func main() {
	fmt.Println("Welcome to json")
	// EncodeJson()
	DecodeJson()
}

func EncodeJson() {
	lcoCourses := []course{
		{"ReactJS BootCamp", 299, "LearnOnlineCode.in", "abc123", []string{"web-dev", "js"}},
		{"Mern BootCamp", 399, "LearnOnlineCode.in", "bcd123", []string{"full-stack", "js"}},
		{"Angular BootCamp", 299, "LearnOnlineCode.in", "sud123", nil},
	}

	//packages json data
	// finalJson, err := json.Marshal(lcoCourses)

	finalJson, err := json.MarshalIndent(lcoCourses, "", "\t")

	if err != nil {
		panic(err)
	}

	fmt.Printf("%s\n", finalJson)
}

func DecodeJson() {
	jsonDataFromWeb := []byte(`
	{
		"coursename": "ReactJS BootCamp",
		"Price": 299,
		"website": "LearnOnlineCode.in",
		"tags": ["web-dev", "js"]
    } 
 `)

	var lcoCourse course

	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid {
		fmt.Println("json was valid")
		json.Unmarshal(jsonDataFromWeb, &lcoCourse)
		fmt.Printf("%#v\n", lcoCourse)
	} else {
		fmt.Println("JSON WAS NOT VALID")
	}

	//some cases where we just want to add key, value pair of data
	var myOnlineData map[string]interface{}
	json.Unmarshal(jsonDataFromWeb, &myOnlineData)
	fmt.Printf("%#v\n", myOnlineData)

	for k, v := range myOnlineData {
		fmt.Printf("key is %v and value is %v and Type is: %T\n", k, v, v)
	}
}
