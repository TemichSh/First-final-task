package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	div := strings.Split(data, ",")
	if len(div) != 3 {
		return 0, "", 0, fmt.Errorf("неккоректный формат")
	}

	step, err := strconv.Atoi(div[0])
	if err != nil || step <= 0 {
		return 0, "", 0, fmt.Errorf("неккоректное кол-во шагов")
	}

	dura, err := time.ParseDuration(div[2])
	if err != nil {
		return 0, "", 0, err
	}

	if dura <= 0 {
		return 0, "", 0, fmt.Errorf("неккоректные данные")
	}

	return step, div[1], dura, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	return (float64(steps) * stepLength) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}

	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	step, types, dura, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var calories float64
	switch types {
	case "Бег":
		calories, err = RunningSpentCalories(step, weight, height, dura)
	case "Ходьба":
		calories, err = WalkingSpentCalories(step, weight, height, dura)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч."+
		"\nДистанция: %.2f км."+
		"\nСкорость: %.2f км/ч"+
		"\nСожгли калорий: %.2f\n", types, dura.Hours(), distance(step, height), meanSpeed(step, height, dura), calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неккоректные данные")
	}

	speed := meanSpeed(steps, height, duration)
	duraInMin := duration.Minutes()
	calories := (weight * speed * duraInMin) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неккоректные данные")
	}

	speed := meanSpeed(steps, height, duration)
	duraInMin := duration.Minutes()
	calories := (weight * speed * duraInMin) / minInH
	calories *= walkingCaloriesCoefficient
	return calories, nil
}
