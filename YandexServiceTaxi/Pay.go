package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

var PayX float64

type PayData struct {
	Distance float64 `json:"distance"`

	PricePerKm float64 `json:"pricePerKm"`

	PricePerMinute float64 `json:"pricePerMinute"`

	Duration float64 `json:"duration"`

	PayX float64 `json:"payx"`
}

func PayMoney() {
	PayX = float64(SumPas / SumTaxi)
	if PayX < 1 {
		PayX = 1
	}
}

func SendPayData(pay float64) error {
	data := PayData{
		Distance:       30,
		PricePerKm:     10,
		PricePerMinute: 10,
		Duration:       30,
		PayX:           pay,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	resp, err := http.Post("http://localhost:8001/Sum/endpoint", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("не удалось отправить данные, код ответа: %d", resp.StatusCode)
	}
	return nil
}
