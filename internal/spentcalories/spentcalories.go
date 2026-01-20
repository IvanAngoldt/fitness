package spentcalories

import (
	"fmt"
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
	dataFields := strings.Split(data, ",")
	if len(dataFields) != 3 {
		return 0, "", 0, fmt.Errorf("неожиданное количество элементов в строке")
	}

	steps, err := strconv.Atoi(dataFields[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка при преобразовании количества шагов: %v", err)
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов не может быть меньше или равно нулю")
	}

	activityType := dataFields[1]
	if activityType == "" {
		return 0, "", 0, fmt.Errorf("тип тренировки не может быть пустым")
	}

	duration, err := time.ParseDuration(dataFields[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка при преобразовании продолжительности: %v", err)
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность не может быть меньше или равно нулю")
	}

	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distance := float64(steps) * stepLength / mInKm

	return distance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := distance(steps, height)
	meanSpeed := distance / duration.Hours()

	return meanSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		return "", fmt.Errorf("ошибка при разборе данных тренировки: %v", err)
	}

	var calories float64
	switch activityType {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("ошибка при расчете потраченных калорий для бега: %v", err)
		}
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("ошибка при расчете потраченных калорий для ходьбы: %v", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activityType)
	}

	distance := distance(steps, height)
	meanSpeed := meanSpeed(steps, height, duration)

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activityType, duration.Hours(), distance, meanSpeed, calories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные параметры тренировки")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	calories := (weight * meanSpeed * duration.Minutes()) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные параметры тренировки")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	calories := (weight * meanSpeed * duration.Minutes()) / minInH
	walkingSpendCalories := calories * walkingCaloriesCoefficient

	return walkingSpendCalories, nil
}
