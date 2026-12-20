package engine

import (
	"errors"
	"fmt"
	"ledger/internal/model"
)

type Transfer struct {
	Tf  map[string]model.Transfer
	Acc map[string]model.Account
}

func NewTransfer(tf map[string]model.Transfer, acc map[string]model.Account) *Transfer {
	return &Transfer{
		Tf:  tf,
		Acc: acc,
	}
}

func (e *Transfer) SendMoney(input model.Transfer) error {
	tf, exists := e.Tf[input.ID]
	if exists {
		if tf.ID == input.ID && tf.Sender == input.Sender && tf.Receiver == input.Receiver && tf.Amount == input.Amount {
			return nil
		} else {
			return errors.New("ID transfer tidak valid")
		}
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

	cekSender, senderExists := e.Acc[input.Sender]
	if !senderExists {
		return errors.New("pengirim tidak ditemukan")
	}
	if err := cekSender.CheckSaldo(input.Amount); err != nil {
		return err
	}
	if err := cekSender.CheckBottomOverflow(input.Amount); err != nil {
		return err
	}

	cekReciever, receiverExists := e.Acc[input.Receiver]
	if !receiverExists {
		return errors.New("penerima tidak ditemukan")
	}
	if err := cekReciever.CheckTopOverflow(input.Amount); err != nil {
		return err
	}

	e.Tf[input.ID] = model.Transfer{
		ID:       input.ID,
		Sender:   input.Sender,
		Receiver: input.Receiver,
		Amount:   input.Amount,
	}

	sender := e.Acc[input.Sender]
	receiver := e.Acc[input.Receiver]

	sender.Debit(input.Amount)
	receiver.Credit(input.Amount)

	e.Acc[input.Sender] = sender
	e.Acc[input.Receiver] = receiver

	fmt.Printf("transfer dari %s ke %s sebesar %d berhasil\n", input.Sender, input.Receiver, input.Amount)

	return nil
}
