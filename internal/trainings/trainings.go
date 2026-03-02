package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Парсинг входящей строки с данными
func (t *Training) Parse(datastring string) (err error) {

	r := strings.Split(datastring, ",")
	if len(r) != 3 {
		return fmt.Errorf("error : there must be 3 parameters")
	}

	steps, err := strconv.Atoi(r[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("the number of steps must be greater than 0")
	}

	t.Steps = steps // Записываем шаги

	t.TrainingType = r[1]

	duration, err := time.ParseDuration(r[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("the duration must be greater than 0")
	}
	t.Duration = duration // Записываем продолжительность

	return nil
}

// Метод формирует и возвращает строку с данными о тренировке, исходя из того, какой тип тренировки был передан
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	calories := 0.0
	switch t.TrainingType {
	case "Бег":
		var err error
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		var err error
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unknown type of training")
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories)

	return result, nil

}
