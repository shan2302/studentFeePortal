package main

import (
	"fmt"
	"log"
	"net/http"

	router "github.com/shan2302/Router"
)

func main() {
	fmt.Println("Student Fees")
	r := router.Router()
	fmt.Println("Server is getting started at 8000: ")
	log.Fatal(http.ListenAndServe(":8000",r))
	fmt.Println("Listen at the server 8000 ...")
}