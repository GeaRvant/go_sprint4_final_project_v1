package daysteps

import (
	"fmt"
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
	strParts := strings.Split(data, ",")
	if len(strParts) != 2 {
		return 0, 0, fmt.Errorf("ошибка: преобразования строки: ожидалось 2 части, получено %d", len(strParts))
	}
	if strParts[0] == "" || strParts[1] == "" {
		return 0, 0, fmt.Errorf("ошибка: строка содержит пустые поля")
	}
	elementToInt, err := strconv.Atoi(strings.TrimSpace(strParts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка: преобразования в int: %w", err)
	}
	if elementToInt <= 0 {
		return 0, 0, fmt.Errorf("ошибка: некорректное количество шагов (%d)", elementToInt)
	}
	duration, err := time.ParseDuration(strings.TrimSpace(strParts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка: парсинга длительности: %w", err)
	}
	return elementToInt, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	walkSteps, walkDuration, err := parsePackage(data)
	if err != nil {
		return fmt.Sprintf("ошибка: при получении данных: %v", err)
	}
	if walkSteps <= 0 {
		return fmt.Sprintf("ошибка: некорректное количество шагов (%d)", walkSteps)
	}
	if walkDuration <= 0 {
		return fmt.Sprintf("ошибка: длительность должна быть больше нуля (%d)", walkDuration)
	}
	distance := (float64(walkSteps) * stepLength) / float64(mInKm)
	calories, err := spentcalories.WalkingSpentCalories(walkSteps, weight, height, walkDuration)
	if err != nil {
		return fmt.Sprintf("ошибка: при получении данных из функции WalkingSpentCalories: %v", err)
	}
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила: %.2f км.\nВы сожгли: %.2f ккал.\n",
		walkSteps, distance, calories)
}
