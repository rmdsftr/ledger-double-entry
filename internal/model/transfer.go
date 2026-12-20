package model

import (
	"errors"
)

type Transfer struct {
	ID       string
	Sender   string
	Receiver string
	Amount   int64
}

func (t *Transfer) ValidateID() error {
	if t.ID == "" {
		return errors.New("transfer ID tidak boleh kosong")
	}
	return nil
}

func (t *Transfer) ValidateName() error {
	if t.Sender == "" {
		return errors.New("pengirim tidak boleh kosong")
	}
	if t.Receiver == "" {
		return errors.New("penerima tidak boleh kosong")
	}

	if t.Sender == t.Receiver {
		return errors.New("Penerima dan pengirim tidak boleh sama")
	}
	return nil
}

func (t *Transfer) ValidateAmount() error {
	if t.Amount < 10000 {
		return errors.New("minimal transfer adalah Rp10.000")
	}
	return nil
}
