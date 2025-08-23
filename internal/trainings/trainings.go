package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	values := strings.Split(datastring, ",")

	if len(values) != 3 {
		return errors.New("length is less than three")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(values[0]))

	if err != nil {
		return err
	}

	duration, err := time.ParseDuration(values[2])

	if err != nil {
		return err
	}

	activity := strings.TrimSpace(values[1])

	if err := spentenergy.ValidateInputs(steps, 1, 1, duration); err != nil {
		return err
	}

	t.Steps = steps
	t.TrainingType = activity
	t.Duration = duration

	return nil
}

func formatTrainingInfo(activity string, steps int, height float64, duration time.Duration, calories float64) string {
	distance := spentenergy.Distance(steps, height)
	meanSpeed := spentenergy.MeanSpeed(steps, height, duration)

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), distance, meanSpeed, calories)
}

func (t Training) ActionInfo() (string, error) {
	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	return formatTrainingInfo(t.TrainingType, t.Steps, t.Height, t.Duration, calories), nil
}
