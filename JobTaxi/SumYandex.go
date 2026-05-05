package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type Infos struct {
	Distance float64 `json:"distance"`

	PricePerKm float64 `json:"pricePerKm"`

	PricePerMinute float64 `json:"pricePerMinute"`

	Duration float64 `json:"duration"`

	Payx float64 `json:"payx"`
}

var Sum float64

var mtx sync.Mutex

func SumHadler(w http.ResponseWriter, r *http.Request) {
	var info Infos
	if err := json.NewDecoder(r.Body).Decode(&info); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Ошибка перевода Json файла: ", err.Error())
		return
	}

	mtx.Lock()
	Sum = ((info.Distance * info.PricePerKm) + (info.Duration * info.PricePerMinute)) * info.Payx
	f := fmt.Sprintf("сумма поездки %d", int(Sum))
	w.Write([]byte(f))
	mtx.Unlock()
}
func main() {
	http.HandleFunc("/Sum", SumHadler)
	http.ListenAndServe(":8001", nil)
}
