package main

import (
	"fmt"
	"ledger/internal/engine"
	"ledger/internal/model"
	"log/slog"
)

func main() {

	acc := make(map[string]model.Account)
	tf := make(map[string]model.Transfer)

	ea := engine.NewAccount(acc)
	et := engine.NewTransfer(tf, acc)

	if err := ea.CreateAccount(model.Account{Nama: "kas", Minus: true}); err != nil {
		fmt.Print(err)
		return
	}
	if err := ea.CreateAccount(model.Account{Nama: "levi"}); err != nil {
		fmt.Print(err)
		return
	}
	if err := ea.CreateAccount(model.Account{Nama: "mikasa"}); err != nil {
		fmt.Println(err)
		return
	}

	if err := et.SendMoney(model.Transfer{ID: "TRX-001", Sender: "kas", Receiver: "levi", Amount: 25000}); err != nil {
		fmt.Println(err)
		return
	}
	if err := et.SendMoney(model.Transfer{ID: "TRX-002", Sender: "kas", Receiver: "mikasa", Amount: 15000}); err != nil {
		fmt.Println(err)
		return
	}

	if err := et.SendMoney(model.Transfer{ID: "TRX-003", Sender: "levi", Receiver: "mikasa", Amount: 12000}); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("====================================================================================")
	slog.Info("CHECK", "KAS", acc["kas"])
	slog.Info("CHECK", "SENDER", acc["levi"])
	slog.Info("CHECK", "RECEIVER", acc["mikasa"])
}
