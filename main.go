package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

var baseURL = "https://url-shortener-1-zkvh.onrender.com"

var database = make(map[string]string)
var file_name = "urls.json"

var chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func loadDB() {
	file, err := os.ReadFile(file_name)
	if err != nil {
		return
	}
	json.Unmarshal(file, &database)

	//converts JSON text file -> Go map
	// 	So file:
	// {
	//   "id1": "https://google.com"
	// }
	// Becomes:
	// db["id1"] = "https://google.com"
}

func saveDB() {

	data, _ := json.Marshal(database)

	// _ ==idc about this value
	//marshall=converts Go map-> JSON file text

	os.WriteFile(file_name, data, 0644)

	//0644-- os specific thing, for permission on operations on file
	// Owner  Group  Others
	// 6           4       4
	//Read+write | read |  read
}

// base62 based encoder
func encode_base62(num int) string {
	if num == 0 {
		return string(chars[0])
	}
	res := ""
	for num > 0 {
		res = string(chars[num%62]) + res
		num /= 62
	}
	return res
}

// func to short url
func shorten(w http.ResponseWriter, r *http.Request) {
	longURL := r.URL.Query().Get("url")
	if longURL == "" {
		fmt.Fprintln(w, "Please provide URL like : /shorten?url=https://google.com")
		return
	}

	id := len(database) + 1
	//converts id -> shortcode
	short := encode_base62(id)

	//example generates, id1, id2 etc which we use in our shortened url
	database[short] = longURL

	saveDB()

	fmt.Fprintln(w, "Shortened URL: "+baseURL+"/"+short)

}

//func to redirect

func redirect(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:] //remove '/'

	longURL := database[code]
	if longURL == "" {
		fmt.Fprintln(w, "Link not found!")
		return
	}

	http.Redirect(w, r, longURL, 302)

}

func main() {
	loadDB()
	http.HandleFunc("/shorten", shorten)
	http.HandleFunc("/", redirect)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server running on : https://url-shortener-1-zkvh.onrender.com/")
	http.ListenAndServe(":"+port, nil)
}
