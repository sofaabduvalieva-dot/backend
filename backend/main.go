package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type People struct {
	Name string
	Age  int
}

var Peoples []People = []People{
	{Name: "Aiber", Age: 23},
	{Name: "Asan", Age: 12},
	{Name: "Taigan", Age: 44},
	{Name: "Meka", Age: 21},
	{Name: "Nurs", Age: 66},
	{Name: "Tash", Age: 71},
}

func getPeoples(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Peoples)
}

func getNames(w http.ResponseWriter, req *http.Request) {

	names := []string{}

	for _, Elem := range Peoples {
		names = append(names, Elem.Name)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(names)
}

func calculationAge(w http.ResponseWriter, req *http.Request) {

	sum := 0
	for _, Elem := range Peoples {
		sum += Elem.Age
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(sum)
}

func main() {
	router := mux.NewRouter()
	router.StrictSlash(true)
	router.HandleFunc("/getPeoples", getPeoples).Methods("GET")
	router.HandleFunc("/getNames", getNames).Methods("GET")
	router.HandleFunc("/calculationAge", calculationAge).Methods("GET")

	fmt.Println("Server is listening...")
	http.ListenAndServe("localhost:8080", router)
}
