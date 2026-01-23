package main

import (
	"fmt"
	"net/http"
)

var data = []string{}

//responsewriter==it lets the server send text, send json, send status codes, and headers

// Send text
// fmt.Fprintln(w, "Hi")
// ️
//  Send JSON
// w.Write([]byte(`{"msg":"ok"}`))

// ️ Send status codes
// w.WriteHeader(404)

// Send headers
// w.Header().Set("Content-Type", "application/json")

// r = everything the user sent to the server

// * == Don’t make a copy ,use the original data

// create
func create(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		fmt.Fprintln(w, "Use POST method!")
		return
	}
	value := r.URL.Query().Get("value")
	// URL me jo value= ke baad likha hai, usko nikaal ke value variable me daal do
	data = append(data, value)
	fmt.Fprintln(w, "Created Item : ", value)
}

// read
func read(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Items Available : ")
	for i, v := range data {
		fmt.Fprintln(w, i, ":", v)
	}
}

//update

func update(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		fmt.Fprintln(w, "Use POST method!")
		return
	}
	index := r.URL.Query().Get("index")
	value := r.URL.Query().Get("value")
	var i int

	// String → number banata hai ie:
	// "2" ko number bana ke i me daal do

	fmt.Sscanf(index, "%d", &i)
	if i < 0 || i >= len(data) {
		fmt.Fprintln(w, "Invalid Index!")
		return
	}
	data[i] = value
	fmt.Fprintln(w, "Updated Item : ", i, " to ", value)
}

// delete
func delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		fmt.Fprintln(w, "Use POST method!")
		return
	}
	index := r.URL.Query().Get("index")
	var i int

	// String → number banata hai ie:
	// "2" ko number bana ke i me daal do
	fmt.Sscanf(index, "%d", &i)
	if i < 0 || i >= len(data) {
		fmt.Fprintln(w, "Invalid Index!")
		return
	}

	// data = ["apple", "banana", "mango"]
	// i = 1

	// So:
	// banana delete karna hai
	// Step by step:
	// data[:i]
	// i = 1
	// data[:1] → ["apple"]
	// data[i+1:]
	// data[2:] → ["mango"]
	// append(data[:i], data[i+1:]...)
	// Means:

	// ["apple"] + ["mango"]
	// Result:

	// ["apple", "mango"]
	// So "banana" hat gaya 😄

	data = append(data[:i], data[i+1:]...)
	// : == slice operator
	// data[:i]== start se i-1 tak, data[i+1:]==i+1 se end tak...hence, i index hatt jaayega!
	fmt.Fprintln(w, "Deleted Item : ", i)
}

func main() {
	http.HandleFunc("/create", create)
	http.HandleFunc("/read", read)
	http.HandleFunc("/update", update)
	http.HandleFunc("/delete", delete)

	fmt.Println("Basic CRUD server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}
