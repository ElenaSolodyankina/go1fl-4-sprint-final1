package spentcalories

import (
	"errors"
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
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("invalid data format")
	}

	step, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}
	if step <= 0 {
		return 0, "", 0, errors.New("steps count must be positive")
	}

	activity := parts[1]
	if activity == "" {
		return 0, "", 0, errors.New("training type not specified")
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("duration must be positive")
	}

	return step, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0
	}

	stepLengthCm := height * stepLengthCoefficient
	distanceCm := float64(steps) * stepLengthCm
	distanceKm := distanceCm / (mInKm)

	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps <= 0 {
		return 0
	}

	distanceKm := distance(steps, height)
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}

	averageSpeed := distanceKm / hours

	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	step, activity, duration, err := parseTraining(data)

	if err != nil {
		return "", err
	}

	averageSpeed := meanSpeed(step, height, duration)
	distanceKm := distance(step, height)

	switch activity {
	case "Бег":
		calories, err := RunningSpentCalories(step, weight, height, duration)
		if err != nil {
			return "", err
		}

		s := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activity, float64(duration.Hours()), distanceKm, averageSpeed, calories)

		return s, nil
	case "Ходьба":
		calories, err := WalkingSpentCalories(step, weight, height, duration)
		if err != nil {
			return "", err
		}

		s := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activity, float64(duration.Hours()), distanceKm, averageSpeed, calories)

		return s, nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("steps, weight, height, and duration must be positive")
	}

	averageSpeed := meanSpeed(steps, height, duration)
	hours := duration.Hours()
	calories := weight * averageSpeed * hours

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("steps, weight, height, and duration must be positive")
	}

	averageSpeed := meanSpeed(steps, height, duration)
	hours := duration.Hours()
	calories := weight * averageSpeed * hours * walkingCaloriesCoefficient

	return calories, nil
}
