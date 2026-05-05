package main

import "sync/atomic"

type Quantity struct {
	Taxi           int
	Passengers     int
	JobTaxi        bool
	ExpectationPas bool
}

var SumTaxi, SumPas int32

func DataTaxi(q *Quantity) {
	if q.JobTaxi == true {
		atomic.AddInt32(&SumTaxi, 1)
	}
	if q.JobTaxi == false {
		atomic.AddInt32(&SumTaxi, -1)
	}
	PayMoney()
}

func DataPas(q *Quantity) {
	if q.ExpectationPas == true {
		atomic.AddInt32(&SumPas, 1)
	}
	if q.ExpectationPas == false {
		atomic.AddInt32(&SumPas, -1)
	}
	PayMoney()
}
