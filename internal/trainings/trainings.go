package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	Personal     personaldata.Personal
}

func (t *Training) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("invalid format")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return fmt.Errorf("invalid steps")
	}

	dur, err := time.ParseDuration(parts[2])
	if err != nil || dur <= 0 {
		return fmt.Errorf("invalid duration")
	}

	t.Steps = steps
	t.TrainingType = parts[1]
	t.Duration = dur
	return nil
}

func (t *Training) ActionInfo() (string, error) {
	if t.Steps <= 0 || t.Duration <= 0 {
		return "", fmt.Errorf("invalid training data")
	}
	if t.Personal.Weight <= 0 || t.Personal.Height <= 0 {
		return "", fmt.Errorf("invalid personal data")
	}

	// расстояние (км)
	distance := float64(t.Steps) * t.Personal.Height * 0.45 / 1000.0
	hours := t.Duration.Hours()
	if hours <= 0 {
		return "", fmt.Errorf("invalid duration hours")
	}

	// скорость км/ч
	speed := distance / hours

	// калории
	var calories float64
	switch t.TrainingType {
	case "Ходьба":
		calories = t.Personal.Weight * distance * 0.5
	case "Бег":
		calories = t.Personal.Weight * distance
	default:
		return "", fmt.Errorf("unknown training type")
	}

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, hours, distance, speed, calories,
	), nil
}

func (t Training) Print() {
	info, err := t.ActionInfo()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Println(info)
}
//я люблю жизнь 