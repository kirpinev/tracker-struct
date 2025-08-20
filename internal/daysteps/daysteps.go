package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	values := strings.Split(datastring, ",")

	if len(values) != 2 {
		return errors.New("length is less than two")
	}

	steps, err := strconv.Atoi(values[0])

	if err != nil {
		return err
	}

	if steps <= 0 {
		return errors.New("number of steps is less than or equal to 0")
	}

	duration, err := time.ParseDuration(strings.TrimSpace(values[1]))

	if err != nil {
		return err
	}

	if duration <= 0 {
		return errors.New("duration must be greater than zero")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		log.Println(err)

		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
