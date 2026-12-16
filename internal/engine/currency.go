package engine

import (
	"strconv"
	"strings"
)

var coinExchangeRates = []struct {
	value int
	name  string
}{
	{10_000_000_000, "Mithril"},
	{100_000_000, "Iridium"},
	{1_000_000, "Platinum"},
	{10_000, "Gold"},
	{100, "Silver"},
	{1, "Bronze"},
}

type Denomination struct {
	Value int
	Name  string
}

type Tender struct {
	amount int
}

func NewTender(amount int) Tender {
	if amount < 0 {
		panic("currency::tender amount cannot be negative")
	}
	return Tender{amount}
}

func (t Tender) String() string {
	var sb strings.Builder
	sb.Grow(60)

	var num [20]byte
	first := true

	for _, d := range t.Denominations() {
		if d.Value == 0 && first {
			continue
		}
		if !first {
			sb.WriteString(", ")
		}
		sb.Write(strconv.AppendInt(num[:0], int64(d.Value), 10))
		sb.WriteString(" ")
		sb.WriteString(d.Name)
		first = false
	}
	return sb.String()
}

// Add adds amount as the lowest denomination, to tender
func (t *Tender) Add(amount int) {
	if amount < 0 {
		panic("currency::adding negative values is an anti-pattern")
	}
	t.amount += amount
}

func (t *Tender) AddTender(v Tender) {
	t.amount += v.amount
}

// Subtract subtracts amount as the lowest denomination, from tender
func (t *Tender) Subtract(amount int) {
	if amount < 0 {
		panic("currency::subtracting a negative amount is an anti-pattern")
	}
	if t.amount < amount {
		panic("currency::cannot subtract into a negative balance")
	}
	t.amount -= amount
}

func (t *Tender) SubtractTender(v Tender) {
	if t.amount < v.amount {
		panic("currency::cannot subtract into a negative balance")
	}
	t.amount -= v.amount
}

func (t Tender) Denominations() []Denomination {
	if t.amount == 0 {
		return []Denomination{}
	}

	coins := make([]Denomination, len(coinExchangeRates))
	remaining := t.amount

	for i, rate := range coinExchangeRates {
		if t.amount >= rate.value {
			coins[i] = Denomination{remaining / rate.value, rate.name}
			remaining %= rate.value
		} else {
			coins[i] = Denomination{0, rate.name}
		}
	}

	return coins
}
