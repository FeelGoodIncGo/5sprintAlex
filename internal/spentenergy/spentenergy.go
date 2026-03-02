package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// Количество калорий, потраченных при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("error: all input parameters must be greater than zero")
	}
	meanSpeed := ((height * stepLengthCoefficient * float64(steps)) / mInKm) / duration.Hours()
	calories := (weight * meanSpeed * duration.Minutes()) / minInH
	calories *= walkingCaloriesCoefficient
	return calories, nil
}

// Количество калорий, потраченных при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("error: all input parameters must be greater than zero")
	}
	meanSpeed := ((height * stepLengthCoefficient * float64(steps)) / mInKm) / duration.Hours()
	calories := (weight * meanSpeed * duration.Minutes()) / minInH
	return calories, nil
}

// Функция принимает количество шагов, рост пользователя и продолжительность активности и возвращает среднюю скорость
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	if steps <= 0 {
		return 0
	}

	// Средняя скорость
	meanSpeed := ((height * stepLengthCoefficient * float64(steps)) / mInKm) / duration.Hours()
	return meanSpeed
}

// Функция принимает количество шагов и рост пользователя, а возвращает дистанцию
func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}

	// Дистанция
	distance := (height * stepLengthCoefficient * float64(steps)) / mInKm
	return distance
}
