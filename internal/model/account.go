package model

import (
	"errors"
	"math"
)

type Account struct {
	Nama  string
	Saldo int64
	Minus bool
}

func (a *Account) CheckSaldo(amount int64) error {
	if !a.Minus {
		if a.Saldo < amount {
			return errors.New("Saldo tidak mencukupi")
		}
	}
	return nil
}

func (a *Account) CheckTopOverflow(amount int64) error {
	if a.Saldo > math.MaxInt64-amount {
		return errors.New("saldo melewati batas maksimal")
	}
	return nil
}

func (a *Account) CheckBottomOverflow(amount int64) error {
	if a.Saldo < math.MinInt64+amount {
		return errors.New("saldo kurang dari batas minimal")
	}
	return nil
}

func (a *Account) Credit(amount int64) {
	a.Saldo += amount
}

func (a *Account) Debit(amout int64) {
	a.Saldo -= amout
}
