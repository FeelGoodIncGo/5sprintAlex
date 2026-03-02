package actioninfo

import "fmt"

//интерфейс DataParser, используется в качестве параметра функции Info
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

//Функция принимает слайс строк с данными о тренировках или прогулках
func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			fmt.Println("Parsing error:", err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Println("Error in generating information:", err)
			continue
		}

		fmt.Println(info)
	}
}
