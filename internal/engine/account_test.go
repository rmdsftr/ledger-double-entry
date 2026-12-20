package engine

import (
	"ledger/internal/model"
	"testing"
)

func TestCreateAccount(t *testing.T) {
	cases := []struct {
		test    string
		repo    map[string]model.Account
		input   model.Account
		hasil   model.Account
		errmMsg string
	}{
		{
			test: "akun-sudah-ada",
			repo: map[string]model.Account{
				"levi": {
					Nama:  "levi",
					Saldo: 30000,
					Minus: false,
				},
			},
			input: model.Account{
				Nama:  "levi",
				Saldo: 0,
			},
			hasil: model.Account{
				Nama:  "levi",
				Saldo: 30000,
				Minus: false,
			},
			errmMsg: "akun dengan nama tersebut sudah digunakan",
		},
		{
			test: "akun-sudah-ada-true",
			repo: map[string]model.Account{
				"levi": {
					Nama:  "levi",
					Saldo: 30000,
					Minus: false,
				},
			},
			input: model.Account{
				Nama:  "levi",
				Saldo: 0,
				Minus: true,
			},
			hasil: model.Account{
				Nama:  "levi",
				Saldo: 30000,
				Minus: false,
			},
			errmMsg: "akun dengan nama tersebut sudah digunakan",
		},
		{
			test: "saldo-awal-tidak-0",
			repo: map[string]model.Account{},
			input: model.Account{
				Nama:  "levi",
				Saldo: 10000,
			},
			hasil:   model.Account{},
			errmMsg: "Saldo awal harus 0",
		},
		{
			test:    "nama-kosong",
			repo:    map[string]model.Account{},
			input:   model.Account{},
			hasil:   model.Account{},
			errmMsg: "nama tidak boleh kosong",
		},
		{
			test: "nama-kosong-ada saldo",
			repo: map[string]model.Account{},
			input: model.Account{
				Saldo: 10000,
			},
			hasil:   model.Account{},
			errmMsg: "nama tidak boleh kosong",
		},
		{
			test: "berhasil-minus-false",
			repo: map[string]model.Account{},
			input: model.Account{
				Nama: "levi",
			},
			hasil: model.Account{
				Nama:  "levi",
				Saldo: 0,
				Minus: false,
			},
			errmMsg: "",
		}, {
			test: "berhasil-minus-true",
			repo: map[string]model.Account{},
			input: model.Account{
				Nama:  "kas",
				Minus: true,
			},
			hasil: model.Account{
				Nama:  "kas",
				Saldo: 0,
				Minus: true,
			},
			errmMsg: "",
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			na := NewAccount(c.repo)
			err := na.CreateAccount(c.input)

			if err != nil {
				if err.Error() != c.errmMsg {
					t.Errorf("seharusnya pesan error: %s", c.errmMsg)
				}
			}

			if na.Acc[c.input.Nama].Nama != c.hasil.Nama {
				t.Errorf("seharusnya nama akun: %s", c.hasil.Nama)
			}
			if na.Acc[c.input.Nama].Saldo != c.hasil.Saldo {
				t.Errorf("seharusnya saldo awal: %d", c.hasil.Saldo)
			}
			if na.Acc[c.input.Nama].Minus != c.hasil.Minus {
				t.Errorf("seharusnya minus: %v", c.hasil.Minus)
			}

			if err == nil && c.errmMsg != "" {
				t.Errorf("seharusnya ada error")
			}
		})
	}
}
