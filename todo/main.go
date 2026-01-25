package main

import (
	"fmt"
	"net/http"
	"os"
)

var PORT = os.Getenv("PORT")
var address = ":" + string(PORT)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Server started in port %v", PORT)
}

func main() {
	http.HandleFunc("/", handler)
	if err := http.ListenAndServe(address, nil); err != nil {
		fmt.Println(err)
	}
}
