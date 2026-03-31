package router

import (
	"github.com/gorilla/mux"
	controller "github.com/shan2302/Controller"
)

func Router() *mux.Router {
	route := mux.NewRouter()
	route.HandleFunc("/addFee",controller.InsertedFees).Methods("POST")
	route.HandleFunc("/addStudent",controller.InsertedStudent).Methods("POST")
	route.HandleFunc("/CheckDetails",controller.GetStudentsDetails).Methods("GET")
	route.HandleFunc("/deleteUser/{id}",controller.DeleteStudent).Methods("DELETE")
	route.HandleFunc("/FeesPaid/{id}",controller.DeleteFees).Methods("DELETE")
	return route
}