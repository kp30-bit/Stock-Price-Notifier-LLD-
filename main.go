package main

import "fmt"

type Subject interface {
	AddObserver(o Observer)
	RemoveObserver(o Observer)
	Notify()
}

type Observer interface {
	Update(ticket string, price int)
}

type Stock struct {
	Ticker    string
	Price     int
	Observers []Observer
}

func (s *Stock) AddObserver(o Observer) {
	s.Observers = append(s.Observers, o)
}

func (s *Stock) RemoveObserver(o Observer) {
	for i, v := range s.Observers {
		if v == o {
			s.Observers = append(s.Observers[:i], s.Observers[i+1:]...)
			return
		}
	}
}

func (s *Stock) Notify() {
	for _, obv := range s.Observers {
		obv.Update(s.Ticker, s.Price)
	}
}

func (s *Stock) SetPrice(price int) {
	s.Price = price
	s.Notify()
}

type User struct {
	Name string
}

func (u *User) Update(ticker string, price int) {
	fmt.Printf("Hey %v, Price update for stock : %v, new price is %vRs\n", u.Name, ticker, price)
}

func main() {
	viviana := &Stock{
		Ticker: "VIVIANA",
		Price:  815,
	}
	kamal := &User{
		Name: "Kamal",
	}
	moho := &User{
		Name: "moho",
	}

	viviana.AddObserver(kamal)
	viviana.AddObserver(moho)
	viviana.SetPrice(1000)
}
