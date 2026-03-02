package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Метод парсит строку с данными формата "678,0h50m" и записывает данные в соответствующие поля структуры DaySteps
func (ds *DaySteps) Parse(datastring string) (err error) {
	//Парсим строку с данными формата "678,0h50m"
	a := strings.Split(datastring, ",")

	if len(a) != 2 {
		return fmt.Errorf("incorrect number of parameters")
	}
	//Преобразовываем первый элемент слайса в шаги
	steps, err := strconv.Atoi(a[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("The number of steps is less than 0")
	}
	ds.Steps = steps //Записываем шаги

	// Преобразовываем второй элемент слайса в time.Duration
	duration, err := time.ParseDuration(a[1])
	if err != nil {
		return err
	}
	ds.Duration = duration //Записываем продолжительность
	if duration <= 0 {
		return fmt.Errorf("duration is less than 0")
	}

	return nil
}

// Метод формирует и возвращает строку с данными о прогулке
func (ds DaySteps) ActionInfo() (string, error) {

	// Дистанция
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Количество сожжённых калорий
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)

	return result, nil

}
