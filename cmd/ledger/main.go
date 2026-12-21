package main

import (
	"ledger/internal/engine"
	"ledger/internal/model"
)

func main() {
	e := engine.New()
	
	e.Register(model.Account{Nama: "kas", Minus: true})
	e.Register(model.Account{Nama: "levi"})
	e.Register(model.Account{Nama: "mikasa"})

	e.Transfer(model.Transfer{ID: "TRX-001", Sender: "kas", Receiver: "levi", Amount: 100000})
	e.Transfer(model.Transfer{ID: "TRX-002", Sender: "kas", Receiver: "mikasa", Amount: 100000})
	e.Transfer(model.Transfer{ID: "TRX-003", Sender: "levi", Receiver: "mikasa", Amount: 25000})
}
