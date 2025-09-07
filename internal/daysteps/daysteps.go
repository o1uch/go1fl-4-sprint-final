package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	sc "github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

var (
	errorInputData          = errors.New("the input data format does not meet the requirements")
	errorCountOfStepsIsZero = errors.New("the count of steps cannot be zero")
	errorDurationIsZero     = errors.New("duration cannot be zero")
)

func parsePackage(data string) (int, time.Duration, error) {

	splitData := strings.Split(data, ",")

	if len(splitData) != 2 {
		return 0, 0, fmt.Errorf("%w: %q", errorInputData, data)
	}

	countOfSteps, err := strconv.Atoi(splitData[0])

	if err != nil {
		return 0, 0, err
	}

	if countOfSteps <= 0 {
		return 0, 0, errorCountOfStepsIsZero
	}

	walkDuration, err := time.ParseDuration(splitData[1])

	if err != nil {
		return 0, 0, err
	}

	if walkDuration <= 0 {
		return 0, 0, errorDurationIsZero
	}

	return countOfSteps, walkDuration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	countOfSteps, walkDuration, err := parsePackage(data)

	if err != nil {
		log.Println(err)
		return ""
	}

	distance := (float64(countOfSteps) * stepLength) / float64(mInKm)

	calories, err := sc.WalkingSpentCalories(countOfSteps, weight, height, walkDuration)

	if err != nil {
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		countOfSteps, distance, calories)

}
