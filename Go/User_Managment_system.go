package main

import "fmt"

func main() {
	users:= map[string]map[string]any{
		"Artin": {
			"City" : "Torronto",
			"Role" : "DevOps & DevSecOps & Cloud Eng",
			"Age" : 17,
		},
		"Arash" : {
			"City" : "Berlin",
			"Role" : "Developer & DevOps & DevSecOps & Cloud Eng & Teacher",
			"Age" : 36,
		},
		"Kian": {
			"City" : "Tehran",
			"Role" : "DevOps",
			"Age" : 17,
		},
		"Sina": {
			"City" : "Tokyo",
			"Role" : "DevOps & DevSecOps & Cloud Eng",
			"Age" : 30,
		},

	}

	var name string
	var object string
	
	fmt.Print("Who You Want? ")
	fmt.Scan(&name)
	fmt.Print("\nWhich Object? ")
	fmt.Scan(&object)
	fmt.Println(name, object, ":", users[name][object])
}

