package spentcalories

import (
	"errors"
	"fmt"
	"log"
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

var (
	errorInputData           = errors.New("the input data format does not meet the requirements")
	errorCountOfStepsIsZero  = errors.New("the count of steps cannot be zero")
	errorDurationIsZero      = errors.New("duration cannot be zero")
	errorNullParameter       = errors.New("the next parameter cannot be zero")
	errorUnknownTrainingType = errors.New("неизвестный тип тренировки")
)

func parseTraining(data string) (int, string, time.Duration, error) {

	splitData := strings.Split(data, ",")

	if len(splitData) != 3 {
		return 0, "", 0, fmt.Errorf("%w: %q", errorInputData, data)
	}

	countOfSteps, err := strconv.Atoi(splitData[0])

	if err != nil {
		return 0, "", 0, err
	}

	if countOfSteps <= 0 {
		return 0, "", 0, errorCountOfStepsIsZero
	}

	activityDuration, err := time.ParseDuration(splitData[2])

	if err != nil {
		return 0, "", 0, err
	}

	if activityDuration <= 0 {
		return 0, "", 0, errorDurationIsZero
	}

	return countOfSteps, splitData[1], activityDuration, nil
}

func distance(steps int, height float64) float64 {

	kmDistance := (height * stepLengthCoefficient * float64(steps)) / mInKm

	return kmDistance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	currDistance := distance(steps, height)

	avgSpeed := currDistance / duration.Hours()

	return avgSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	countOfSteps, typeOfActivity, activityDuration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}

	kmDistance := distance(countOfSteps, height)
	avgSpeed := meanSpeed(countOfSteps, height, activityDuration)
	var spentCalories float64

	switch typeOfActivity {
	case "Бег":
		spentCalories, err = RunningSpentCalories(countOfSteps, weight, height, activityDuration)

		if err != nil {
			return "", err
		}
	case "Ходьба":
		spentCalories, err = WalkingSpentCalories(countOfSteps, weight, height, activityDuration)

		if err != nil {
			return "", err
		}
	default:
		return "", errorUnknownTrainingType
	}

	outputStatistics := fmt.Sprintf(
		"Тип тренировки: %v\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		typeOfActivity, activityDuration.Hours(), kmDistance, avgSpeed, spentCalories)

	return outputStatistics, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("%w - %v: %d", errorNullParameter, "steps", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("%w - %v: %f", errorNullParameter, "weight", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("%w - %v: %f", errorNullParameter, "height", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%w - %v: %d", errorNullParameter, "duration", duration)
	}

	meanSpeed := meanSpeed(steps, height, duration)

	burnedCalories := (weight * duration.Minutes() * meanSpeed) / minInH

	return burnedCalories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	burnedCalories, err := RunningSpentCalories(steps, weight, height, duration)

	if err != nil {
		return 0, err
	}

	return burnedCalories * walkingCaloriesCoefficient, nil

}
