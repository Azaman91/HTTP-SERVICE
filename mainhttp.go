package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

var sum = 0
var mttx = sync.Mutex{}

func handlerSumma(w http.ResponseWriter, r *http.Request) {
	httpReadBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("Произошла ошибка, попробуйте снова. Ошибка:", err.Error())
		return
	}

	read := string(httpReadBody)
	httpread, err := strconv.Atoi(read)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("Произошла ошибка суммы,попробуйте снова. Ошибка:", err.Error())
		return
	}
	if httpread < 0 {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("Произошла ошибка: Сумма не может быть отрицательной")
		w.Write([]byte("Произошла ошибка: Сумма не может быть отрицательной"))
		return
	}
	mttx.Lock()
	sum = httpread
	fmt.Println("Сумма успешно установлена, Сумма: ", sum)
	w.Write([]byte("Сумма успешно установлена!"))
	mttx.Unlock()

}

func handlersPay(w http.ResponseWriter, r *http.Request) {
	httpReadBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("Произошла ошибка, попробуйте снова.")
		return
	}
	read := string(httpReadBody)
	httpread, err := strconv.Atoi(read)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("Произошла ошибка чтения карты,попробуйте снова.")
		return
	}
	if httpread < 0 {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("Произошла ошибка: Баланс не может быть отрицательным")
		w.Write([]byte("Произошла ошибка: Баланс не может быть отрицательным"))
		return
	}

	mttx.Lock()
	currentSum := sum
	mttx.Unlock()

	if httpread-currentSum >= 0 {
		httpread -= currentSum
		b := fmt.Sprintln("Баланс: ", httpread)
		fmt.Println("Оплата прошла успешно! Баланс: ", httpread)
		w.Write([]byte(b))
	} else {
		w.WriteHeader(http.StatusPaymentRequired)
		fmt.Println("Недостаточно средств!")
		return
	}
}
func main() {
	fmt.Println("Запускаю HTTP сервер")
	http.HandleFunc("/summa", handlerSumma)
	http.HandleFunc("/pay", handlersPay)

	err := http.ListenAndServe(":9081", nil)
	if err != nil {
		fmt.Println("HTTP закончил работу по причине: ", err.Error())
	}
}
