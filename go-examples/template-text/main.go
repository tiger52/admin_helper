package main

import (
	"os"
	"strings"
	"text/template"
)

type Order struct {
	CustomerName string
	Item         string
	Quantity     int
	Price        float64
	Domain       string
}

func main() {
	// Визначаємо шаблон
	const orderTemplate = `Замовлення:
Покупець: {{.CustomerName}}
Товар: {{.Item}}
Кількість: {{.Quantity}}
Ціна за одиницю: {{printf "%.2f" .Price}} грн
Загальна вартість: {{printf "%.2f" (mul .Price .Quantity)}} грн
Домен: {{ replace .Domain "." "-" -1 | replace "trololo-" ""}}
`

	// Створюємо шаблон і додаємо функцію
	// Функція для заміни підрядків
	funcMap := template.FuncMap{
		"mul": func(a float64, b int) float64 {
			return a * float64(b)
		},
		"replace": strings.Replace,
	}

	tmpl := template.Must(template.New("order").Funcs(funcMap).Parse(orderTemplate))

	// Дані для підстановки
	order := Order{
		CustomerName: "Іван Петренко",
		Item:         "Навушники",
		Quantity:     3,
		Price:        499.90,
		Domain:       "trololo.petrenko.com",
	}

	// Рендеримо в stdout
	err := tmpl.Execute(os.Stdout, order)
	if err != nil {
		panic(err)
	}
}

