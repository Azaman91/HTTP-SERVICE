package main

import (
	"io"
	"net/http"
)

func JobHandler(w http.ResponseWriter, r *http.Request) {
	s := *&Quantity{}
	httpRead, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	read := string(httpRead)
	if read == "true" {
		s.JobTaxi = true
	} else if read == "false" {
		s.JobTaxi = false
	}
	DataTaxi(&s)
}

func PasHadler(w http.ResponseWriter, r *http.Request) {
	s := *&Quantity{}
	httpRead, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	read := string(httpRead)
	if read == "true" {
		s.ExpectationPas = true
	} else if read == "false" {
		s.ExpectationPas = false
	}
	DataPas(&s)
}
func main() {
	http.HandleFunc("/Job", JobHandler)
	http.HandleFunc("/Pes", PasHadler)
	http.ListenAndServe(":9011", nil)
}
