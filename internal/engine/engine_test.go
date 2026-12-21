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
			na := New()
			err := na.createAccount(c.input)

			if err != nil {
				if err.Error() != c.errmMsg {
					t.Errorf("seharusnya pesan error: %s", c.errmMsg)
				}
			}

			if na.acc[c.input.Nama].Nama != c.hasil.Nama {
				t.Errorf("seharusnya nama akun: %s", c.hasil.Nama)
			}
			if na.acc[c.input.Nama].Saldo != c.hasil.Saldo {
				t.Errorf("seharusnya saldo awal: %d", c.hasil.Saldo)
			}
			if na.acc[c.input.Nama].Minus != c.hasil.Minus {
				t.Errorf("seharusnya minus: %v", c.hasil.Minus)
			}

			if err == nil && c.errmMsg != "" {
				t.Errorf("seharusnya ada error")
			}
		})
	}
}

func TestSendMoney(t *testing.T) {
	cases := []struct {
		test          string
		repoAccs      map[string]model.Account
		repoTransfer  map[string]model.Transfer
		input         model.Transfer
		hasil         model.Transfer
		saldoSender   int64
		saldoReciever int64
		saldoKas      int64
		errMsg        string
	}{
		{
			test: "idempotency-sama",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{
				"TRX-001": {
					ID:       "TRX-001",
					Sender:   "mikasa",
					Receiver: "levi",
					Amount:   25000,
				},
			},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   25000,
			},
			hasil: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   25000,
			},
			saldoSender:   70000,
			saldoReciever: 10000,
			saldoKas:      -80000,
			errMsg:        "",
		},
		{
			test: "idempotency-beda",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -95000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
				"eren": {
					Nama:  "eren",
					Saldo: 15000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{
				"TRX-001": {
					ID:       "TRX-001",
					Sender:   "mikasa",
					Receiver: "levi",
					Amount:   25000,
				},
			},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "eren",
				Amount:   25000,
			},
			hasil: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   25000,
			},
			saldoSender:   70000,
			saldoReciever: 15000,
			saldoKas:      -95000,
			errMsg:        "ID transfer tidak valid",
		},
		{
			test: "ID-tf-kosong",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   25000,
			},
			hasil:         model.Transfer{},
			saldoSender:   70000,
			saldoReciever: 10000,
			saldoKas:      -80000,
			errMsg:        "transfer ID tidak boleh kosong",
		},
		{
			test: "pengirim-kosong",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "",
				Receiver: "levi",
				Amount:   25000,
			},
			hasil:         model.Transfer{},
			saldoSender:   0,
			saldoReciever: 10000,
			saldoKas:      -80000,
			errMsg:        "pengirim tidak boleh kosong",
		},
		{
			test: "penerima-kosong",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "",
				Amount:   25000,
			},
			hasil:         model.Transfer{},
			saldoSender:   70000,
			saldoReciever: 0,
			saldoKas:      -80000,
			errMsg:        "penerima tidak boleh kosong",
		},
		{
			test: "pengirim-penerima-sama",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -20000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 20000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "levi",
				Receiver: "levi",
				Amount:   17000,
			},
			hasil:         model.Transfer{},
			saldoSender:   20000,
			saldoReciever: 20000,
			saldoKas:      -20000,
			errMsg:        "Penerima dan pengirim tidak boleh sama",
		},
		{
			test: "pengirim-tidak-terdaftar",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -20000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 20000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   17000,
			},
			hasil:         model.Transfer{},
			saldoSender:   0,
			saldoReciever: 20000,
			saldoKas:      -20000,
			errMsg:        "pengirim tidak ditemukan",
		},
		{
			test: "penerima-tidak-terdaftar",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -20000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 20000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "levi",
				Receiver: "mikasa",
				Amount:   17000,
			},
			hasil:         model.Transfer{},
			saldoSender:   20000,
			saldoReciever: 0,
			saldoKas:      -20000,
			errMsg:        "penerima tidak ditemukan",
		},
		{
			test: "saldo-tidak-cukup",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "levi",
				Receiver: "mikasa",
				Amount:   25000,
			},
			hasil:         model.Transfer{},
			saldoSender:   10000,
			saldoReciever: 70000,
			saldoKas:      -80000,
			errMsg:        "Saldo tidak mencukupi",
		},
		{
			test: "saldo-sisa-nol",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "levi",
				Receiver: "mikasa",
				Amount:   10000,
			},
			hasil: model.Transfer{
				ID:       "TRX-001",
				Sender:   "levi",
				Receiver: "mikasa",
				Amount:   10000,
			},
			saldoSender:   0,
			saldoReciever: 80000,
			saldoKas:      -80000,
			errMsg:        "",
		},
		{
			test: "nominal-transfer-kurang",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   9000,
			},
			hasil:         model.Transfer{},
			saldoSender:   70000,
			saldoReciever: 10000,
			saldoKas:      -80000,
			errMsg:        "minimal transfer adalah Rp10.000",
		},
		{
			test: "nominal-negatif",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   -25000,
			},
			hasil:         model.Transfer{},
			saldoSender:   70000,
			saldoReciever: 10000,
			saldoKas:      -80000,
			errMsg:        "minimal transfer adalah Rp10.000",
		},
		{
			test: "kirim-pas-batas",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   10000,
			},
			hasil: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   10000,
			},
			saldoSender:   60000,
			saldoReciever: 20000,
			saldoKas:      -80000,
			errMsg:        "",
		},
		{
			test: "overflow-minimum",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -9223372036854775807,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 0,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "kas",
				Receiver: "levi",
				Amount:   20000,
			},
			hasil:         model.Transfer{},
			saldoSender:   -9223372036854775807,
			saldoReciever: 0,
			saldoKas:      -9223372036854775807,
			errMsg:        "saldo kurang dari batas minimal",
		},
		{
			test: "overflow-maksimum",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -9223372036854775807,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 25000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 9223372036854775805,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "levi",
				Receiver: "mikasa",
				Amount:   15000,
			},
			hasil:         model.Transfer{},
			saldoSender:   25000,
			saldoReciever: 9223372036854775805,
			saldoKas:      -9223372036854775807,
			errMsg:        "saldo melewati batas maksimal",
		},
		{
			test: "berhasil",
			repoAccs: map[string]model.Account{
				"kas": {
					Nama:  "kas",
					Saldo: -80000,
					Minus: true,
				},
				"levi": {
					Nama:  "levi",
					Saldo: 10000,
					Minus: false,
				},
				"mikasa": {
					Nama:  "mikasa",
					Saldo: 70000,
					Minus: false,
				},
			},
			repoTransfer: map[string]model.Transfer{},
			input: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   17000,
			},
			hasil: model.Transfer{
				ID:       "TRX-001",
				Sender:   "mikasa",
				Receiver: "levi",
				Amount:   17000,
			},
			saldoSender:   53000,
			saldoReciever: 27000,
			saldoKas:      -80000,
			errMsg:        "",
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			nt := New()
			err := nt.sendMoney(c.input)

			if err != nil {
				if err.Error() != c.errMsg {
					t.Errorf("seharusnya pesan error: %s", c.errMsg)
				}
			}

			if c.repoAccs["kas"].Saldo != c.saldoKas {
				t.Errorf("seharusnya saldo di sistem kas: %d", c.saldoKas)
			}
			if c.repoAccs[c.input.Sender].Saldo != c.saldoSender {
				t.Errorf("seharusnya saldo sender: %d", c.saldoSender)
			}
			if c.repoAccs[c.input.Receiver].Saldo != c.saldoReciever {
				t.Errorf("seharusnya saldo receiver: %d", c.saldoReciever)
			}
			if c.repoTransfer[c.input.ID].ID != c.hasil.ID {
				t.Errorf("seharusnya hasil ID transfer: %v", c.hasil.ID)
			}
			if c.repoTransfer[c.input.ID].Sender != c.hasil.Sender {
				t.Errorf("seharusnya hasil sender transfer: %v", c.hasil.Sender)
			}
			if c.repoTransfer[c.input.ID].Receiver != c.hasil.Receiver {
				t.Errorf("seharusnya hasil receiver transfer: %v", c.hasil.Receiver)
			}
			if c.repoTransfer[c.input.ID].Amount != c.hasil.Amount {
				t.Errorf("seharusnya hasil amount transfer: %v", c.hasil.Amount)
			}

			if err == nil && c.errMsg != "" {
				t.Error("seharusnya ada error")
			}
		})
	}
}
