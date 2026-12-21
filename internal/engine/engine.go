package engine

import (
	"errors"
	"fmt"
	"ledger/internal/model"
)

type register struct {
	data model.Account
	result chan error
}

type transfer struct {
	data model.Transfer
	result chan error
}

type antrean struct {
	qtf chan transfer
	qrg chan register
}

type Engine struct {
	tf  map[string]model.Transfer
	acc map[string]model.Account
	q antrean
}

func New() *Engine {
	e := &Engine{
		tf:  make(map[string]model.Transfer),
		acc: map[string]model.Account{},
		q: antrean{
			qtf: make(chan transfer),
			qrg: make(chan register),
		},
	}

	go e.teller()

	return e
}

func (e *Engine) teller() {
	for {
		select {
		case t := <- e.q.qtf:
			err := e.sendMoney(t.data)
			t.result <- err
		case r := <- e.q.qrg:
			err := e.createAccount(r.data)
			r.result <- err
		}
	}
}

func (e *Engine) Transfer(input model.Transfer) error {
	res := make(chan error, 1)
	e.q.qtf <- transfer{data: input, result: res}
	return <- res
}

func (e *Engine) Register(input model.Account) error {
	res := make(chan error, 1)
	e.q.qrg <- register{data: input, result: res}
	return <- res
}

func (e *Engine) createAccount(input model.Account) error {
	if input.Nama == "" {
		return errors.New("nama tidak boleh kosong")
	}

	if _, exists := e.acc[input.Nama]; exists {
		return errors.New("akun dengan nama tersebut sudah digunakan")
	}

	if input.Saldo != 0 {
		return errors.New("Saldo awal harus 0")
	}

	e.acc[input.Nama] = model.Account{
		Nama:  input.Nama,
		Saldo: 0,
		Minus: input.Minus,
	}

	fmt.Printf("akun %s berhasil dibuat\n", input.Nama)

	return nil
}

func (e *Engine) sendMoney(input model.Transfer) error {
	tf, exists := e.tf[input.ID]
	if exists {
		if tf.ID == input.ID && tf.Sender == input.Sender && tf.Receiver == input.Receiver && tf.Amount == input.Amount {
			return nil
		}
		return errors.New("ID transfer tidak valid")
	}

	if err := input.ValidateID(); err != nil {
		return err
	}

	if err := input.ValidateName(); err != nil {
		return err
	}

	if err := input.ValidateAmount(); err != nil {
		return err
	}

	cekSender, senderExists := e.acc[input.Sender]
	if !senderExists {
		return errors.New("pengirim tidak ditemukan")
	}
	if err := cekSender.CheckSaldo(input.Amount); err != nil {
		return err
	}
	if err := cekSender.CheckBottomOverflow(input.Amount); err != nil {
		return err
	}

	cekReciever, receiverExists := e.acc[input.Receiver]
	if !receiverExists {
		return errors.New("penerima tidak ditemukan")
	}
	if err := cekReciever.CheckTopOverflow(input.Amount); err != nil {
		return err
	}

	e.tf[input.ID] = model.Transfer{
		ID:       input.ID,
		Sender:   input.Sender,
		Receiver: input.Receiver,
		Amount:   input.Amount,
	}

	sender := e.acc[input.Sender]
	receiver := e.acc[input.Receiver]

	sender.Debit(input.Amount)
	receiver.Credit(input.Amount)

	e.acc[input.Sender] = sender
	e.acc[input.Receiver] = receiver

	fmt.Printf("transfer dari %s ke %s sebesar %d berhasil\n", input.Sender, input.Receiver, input.Amount)

	return nil
}
