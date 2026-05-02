package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	div := strings.Split(data, ",")

	if len(div) != 2 {
		return 0, 0, fmt.Errorf("неккоректный формат!")
	}

	step, err := strconv.Atoi(div[0])
	if err != nil || step <= 0 {
		return 0, 0, fmt.Errorf("неккоректное кол-во шагов!")
	}

	dura, err := time.ParseDuration(div[1])
	if err != nil {
		return 0, 0, err
	}

	if dura <= 0 {
		return 0, 0, fmt.Errorf("неккоректные данные")
	}
	return step, dura, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	step, dura, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	if step <= 0 {
		return ""
	}

	dist := (stepLength * float64(step)) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(step, weight, height, dura)
	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", step, dist, calories)
}
