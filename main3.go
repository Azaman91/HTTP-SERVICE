package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

var mtx = sync.Mutex{}
var money = 1000
var bank = 0

func handlerPay(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Произошла ошибка во время получения данных")
		return
	}
	read := string(httpRequestBody)
	httpread, err := strconv.Atoi(read)
	if err != nil {
		fmt.Println("Произошла ошибка чтения")
		return
	}

	mtx.Lock()
	if money-httpread >= 0 {
		money -= httpread
		fmt.Println("Оплата прошла успешно! Баланс: ", money)
	} else {
		fmt.Println("Недостаточно денег для данной операции.")
	}
	mtx.Unlock()
}
func handlerbank(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Произошла ошибка во время получения данных")
		return
	}
	read := string(httpRequestBody)
	httpread, err := strconv.Atoi(read)
	if err != nil {
		fmt.Println("Произошла ошибка чтения")
		return
	}

	mtx.Lock()
	if money-httpread >= 0 {
		money -= httpread
		bank += httpread
		fmt.Println("Копилка успешно пополнена! Баланс: ", money)
	} else {
		fmt.Println("Недостаточно денег для данной операции.")
	}
	mtx.Unlock()
}
func main() {
	http.HandleFunc("/pay", handlerPay)
	http.HandleFunc("/bank", handlerbank)
	fmt.Println("Запускаю HTTP сервер")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Произошла ошибка", err.Error())
	}
}
