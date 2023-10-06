package main

import (
	"fmt"
	"groupie-tracker/resources"
	"net/http"
)

func main() {

	PORT := ":2711"

	http.Handle("/app/", http.StripPrefix("/app/", http.FileServer(http.Dir("./app"))))
	http.HandleFunc("/", resources.Home)
	http.HandleFunc("/details", resources.Details)

	fmt.Printf("\n\t\033[1;32m⦿ SERVER STARTED:\033[0m \033[1mListening on port %v   👉 http://localhost%v\033[0m\n\n", PORT, PORT)
	http.ListenAndServe(PORT, nil)
}
