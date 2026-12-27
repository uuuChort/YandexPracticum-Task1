package spentcalories

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	walkingCaloriesCoefficient = 0.5 // коэффициент для ходьбы
	stepLength                 = 0.65
)

// Возвращает: steps, activity, duration, error
func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("неверный формат данных")
	}

	activity := strings.TrimSpace(parts[0])
	if activity != "бег" && activity != "ходьба" {
		return 0, "", 0, errors.New("неизвестный вид активности")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга шагов: %w", err)
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("количество шагов должно быть больше 0")
	}

	duration, err := time.ParseDuration(strings.TrimSpace(parts[2]))
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга длительности: %w", err)
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("длительность должна быть больше 0")
	}

	return steps, activity, duration, nil
}

// distance возвращает дистанцию в километрах.
func distance(steps int, height float64) float64 {
	stepLengthMeters := height * 0.45 / 100.0
	return float64(steps) * stepLengthMeters / 1000.0
}

// meanSpeed возвращает среднюю скорость в км/ч.
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	dist := distance(steps, height)
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	return dist / hours
}

// RunningSpentCalories рассчитывает калории для бега.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные параметры")
	}

	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * speed * minutes) / 60.0

	return calories, nil
}

// WalkingSpentCalories рассчитывает калории для ходьбы.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные параметры")
	}

	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * speed * minutes) / 60.0

	// Применяем коэффициент для ходьбы
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

// TrainingInfo возвращает строку с информацией о тренировке.
func TrainingInfo(data string, weight, height float64) string {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		return ""
	}

	var calories float64
	var errCal error

	switch activity {
	case "бег":
		calories, errCal = RunningSpentCalories(steps, weight, height, duration)
	case "ходьба":
		calories, errCal = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return ""
	}

	if errCal != nil {
		return ""
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), dist, speed, calories)
}