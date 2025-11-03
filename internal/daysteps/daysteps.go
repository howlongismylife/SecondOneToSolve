package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("invalid input")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return errors.New("invalid steps")
	}
	dur, err := time.ParseDuration(parts[1])
	if err != nil || dur <= 0 {
		return errors.New("invalid duration")
	}
	ds.Steps = steps
	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 || ds.Duration <= 0 {
		return "", errors.New("invalid data")
	}
	if ds.Weight <= 0 || ds.Height <= 0 {
		return "", errors.New("invalid personal data")
	}

	distanceKm := float64(ds.Steps) * ds.Height * 0.45 / 1000.0
	calories := ds.Weight * distanceKm * 0.5

	out := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distanceKm, calories,
	)
	return out, nil
}
