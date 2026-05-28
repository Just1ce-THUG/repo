package main

import "fmt"

// Factories
type AbstractFactory interface {
	CreateCard() Card
	CreatePresent() Present
	CreateCake() Cake
}

type NYFactory struct{}

func (NYFactory) CreateCard() Card       { return NYCard{} }
func (NYFactory) CreatePresent() Present { return NYPresent{} }
func (NYFactory) CreateCake() Cake       { return NYCard{} }

type BDFactory struct{}

func (BDFactory) CreateCard() Card       { return BDCard{} }
func (BDFactory) CreatePresent() Present { return BDCard{} }
func (BDFactory) CreateCake() Cake       { return BDCake{} }

type MFactory struct{}

func (MFactory) CreateCard() Card       { return MCard{} }
func (MFactory) CreatePresent() Present { return MCard{} }
func (MFactory) CreateCake() Cake       { return MCake{} }

// Items
type Card interface {
	Description() string
}

type Present interface {
	Description() string
}

type Cake interface {
	Description() string
}

type NYCard struct{}
type BDCard struct{}
type MCard struct{}

func (NYCard) Description() string { return "NYCard" }
func (BDCard) Description() string { return "BDCard" }
func (MCard) Description() string  { return "MCard" }

type NYPresent struct{}
type BDPresent struct{}
type MPresent struct{}

func (NYPresent) Description() string { return "NYPresent" }
func (BDPresent) Description() string { return "BDPresent" }
func (MPresent) Description() string  { return "MPresent" }

type NYCake struct{}
type BDCake struct{}
type MCake struct{}

func (NYCake) Description() string { return "NYCake" }
func (BDCake) Description() string { return "BDCake" }
func (MCake) Description() string  { return "MCake" }

func main() {
	fmt.Println("=== Тест AbstractFactory ===")

	// Тест 1: Новогодняя фабрика
	nyFactory := NYFactory{}
	fmt.Println("NY Factory:")
	fmt.Println("  Card:   ", nyFactory.CreateCard().Description())
	fmt.Println("  Present:", nyFactory.CreatePresent().Description())
	fmt.Println("  Cake:   ", nyFactory.CreateCake().Description())

	// Тест 2: Фабрика на День Рождения
	bdFactory := BDFactory{}
	fmt.Println("\nBD Factory:")
	fmt.Println("  Card:   ", bdFactory.CreateCard().Description())
	fmt.Println("  Present:", bdFactory.CreatePresent().Description())
	fmt.Println("  Cake:   ", bdFactory.CreateCake().Description())

	// Тест 3: Фабрика на 8 Марта
	mFactory := MFactory{}
	fmt.Println("\nMarch 8 Factory:")
	fmt.Println("  Card:   ", mFactory.CreateCard().Description())
	fmt.Println("  Present:", mFactory.CreatePresent().Description())
	fmt.Println("  Cake:   ", mFactory.CreateCake().Description())
}
