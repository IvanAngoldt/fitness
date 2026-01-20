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
	dataFields := strings.Split(data, ",")
	if len(dataFields) != 2 {
		return 0, 0, fmt.Errorf("неожиданное количество элементов в строке")
	}

	steps, err := strconv.Atoi(dataFields[0])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка при преобразовании количества шагов: %v", err)
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов не может быть меньше или равно нулю")
	}

	duration, err := time.ParseDuration(dataFields[1])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка при преобразовании продолжительности: %v", err)
	}

	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность не может быть меньше или равно нулю")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("Ошибка: %v", err)
		return ""
	}

	distance := float64(steps) * stepLength / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Printf("Ошибка при расчете потраченных калорий: %v", err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
