package engine

import (
	"errors"
	"fmt"
	"ledger/internal/model"
)

type Account struct {
	Acc map[string]model.Account
}

func NewAccount(acc map[string]model.Account) *Account {
	return &Account{
		Acc: acc,
	}
}

func (e *Account) CreateAccount(input model.Account) error {
	if input.Nama == "" {
		return errors.New("nama tidak boleh kosong")
	}

	if _, exists := e.Acc[input.Nama]; exists {
		return errors.New("akun dengan nama tersebut sudah digunakan")
	}

	if input.Saldo != 0 {
		return errors.New("Saldo awal harus 0")
	}

	e.Acc[input.Nama] = model.Account{
		Nama:  input.Nama,
		Saldo: 0,
		Minus: input.Minus,
	}

	fmt.Printf("akun %s berhasil dibuat\n", input.Nama)

	return nil
}
