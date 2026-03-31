package controller

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	database "github.com/shan2302/Database"
	models "github.com/shan2302/Models"
)

func InsertedFees(w http.ResponseWriter,r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Allow-Control-Allow-Methods","POST")
	
	var fee models.FeeStructure
	_ = json.NewDecoder(r.Body).Decode(&fee)
	fmt.Println(fee)
	database.InsertFees(fee)
	json.NewEncoder(w).Encode(fee)
}

func InsertedStudent(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Allow-Control-Allow-Methods","POST")

	var student models.Student
	_ = json.NewDecoder(r.Body).Decode(&student)
	database.InsertStudent(student)
	json.NewEncoder(w).Encode(student)
}

func GetStudentsDetails(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Allow-Control-Allow-Methods","GET")
	allStudent := database.GetStudentsDetails()
	json.NewEncoder(w).Encode(allStudent)
}

func DeleteStudent(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Allow-Control-Allow-Methods","DELETE")
	params := mux.Vars(r)
	database.DeleteStudent(params["id"])
	fmt.Println("Checking",params["id"])
	json.NewEncoder(w).Encode(params["id"])
}

func DeleteFees(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Allow-Control-Allow-Methods","DELETE")
	params := mux.Vars(r)
	database.DeleteFees(params["id"])
	fmt.Println("Checking",params["id"])
	json.NewEncoder(w).Encode(params["id"])
}