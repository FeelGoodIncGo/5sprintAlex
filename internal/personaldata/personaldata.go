package personaldata

import "fmt"

// Структура Personal будет встроена в другие структуры
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Выводит данные структуры на экран
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f кг.\n", p.Weight)
	fmt.Printf("Рост: %.2f м.\n", p.Height)
}
