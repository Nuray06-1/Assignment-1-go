package Wallet

import (
	"errors"
	"fmt"
	"time"
)

type TransactionType int

const (
	Add TransactionType = iota
	Spend
)

type Transaction struct {
	Kind      TransactionType
	Amount    float64
	CreatedAt time.Time
	Note      string
}

type Wallet struct {
	balance float64
	history []Transaction
}

func NewWallet() *Wallet {
	return &Wallet{
		balance: 0,
		history: make([]Transaction, 0),
	}
}

func (w *Wallet) AddMoney(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be > 0")
	}
	w.balance += amount
	w.history = append(w.history, Transaction{
		Kind:      Add,
		Amount:    amount,
		CreatedAt: time.Now(),
		Note:      "Manual add",
	})
	return nil
}

func (w *Wallet) SpendMoney(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be > 0")
	}
	if amount > w.balance {
		return fmt.Errorf("not enough balance (need %.2f, have %.2f)", amount, w.balance)
	}
	w.balance -= amount
	w.history = append(w.history, Transaction{
		Kind:      Spend,
		Amount:    amount,
		CreatedAt: time.Now(),
		Note:      "Manual spend",
	})
	return nil
}

func (w *Wallet) GetBalance() float64 {
	return w.balance
}

func (w *Wallet) ProcessTransactions(txns []Transaction) {
	fmt.Println("\nProcessing transactions...")
	for i := range txns {
		if txns[i].CreatedAt.IsZero() {
			txns[i].CreatedAt = time.Now()
		}

		switch txns[i].Kind {
		case Add:
			err := w.AddMoney(txns[i].Amount)
			if err != nil {
				fmt.Printf("Txn #%d ADD failed: %v\n", i+1, err)
			} else {
				fmt.Printf("Txn #%d ADD %.2f OK (balance=%.2f)\n", i+1, txns[i].Amount, w.balance)
			}
		case Spend:
			err := w.SpendMoney(txns[i].Amount)
			if err != nil {
				fmt.Printf("Txn #%d SPEND failed: %v\n", i+1, err)
			} else {
				fmt.Printf("Txn #%d SPEND %.2f OK (balance=%.2f)\n", i+1, txns[i].Amount, w.balance)
			}
		default:
			fmt.Printf("Txn #%d skipped: unknown kind\n", i+1)
		}
	}
}

func (w *Wallet) PrintHistory() {
	if len(w.history) == 0 {
		fmt.Println("No transactions yet.")
		return
	}
	fmt.Println("\nTransaction history:")
	for i, t := range w.history {
		kind := "ADD"
		if t.Kind == Spend {
			kind = "SPEND"
		}
		fmt.Printf("%d) %s | %.2f | %s | %s\n", i+1, kind, t.Amount, t.CreatedAt.Format(time.RFC3339), t.Note)
	}
}
