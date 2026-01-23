package main

import (
	"fmt"
	"net/http"
)

// w=output
// r=input

// home route
func home_route(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "URL SHORTENER SERVER IS RUNNING!", r.URL.Path)
}

//health check  route

func health_check_route(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "OK", r.URL.Path)
}

func main() {
	//route mapping
	http.HandleFunc("/", home_route)
	http.HandleFunc("/health", health_check_route)

	//start the server
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}
