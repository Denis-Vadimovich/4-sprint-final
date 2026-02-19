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

// parseTraining - преоразует строку в кол-во шагов, вид активности и продолжительность
func parseTraining(data string) (int, string, time.Duration, error) {

	//деление сроки на слайсы, обработка ошибок
	dataParse := strings.Split(data, ",")
	if len(dataParse) != 3 {
		return 0, "", 0, errors.New("ОШИБКА! - неверный формат данных")
	}

	//преобразование кол-во шагов в int, обработка ошибок
	steps, err := strconv.Atoi(dataParse[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("ОШИБКА! - кол-во шагов должно быть больше 0")
	}

	//преобразование проддолжительности в time.Duration, обработка ошибок
	duration, err := time.ParseDuration(dataParse[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("ОШИБКА! - Время должно быть больше 0")
	}

	//тип тренировки
	typeTraining := dataParse[1]
	return steps, typeTraining, duration, nil
}

// distance - расчтё дистанции тренировки в км
func distance(steps int, height float64) float64 {
	return height * stepLengthCoefficient * float64(steps) / mInKm
}

// meanSpeed - вычисление средней скорости км/ч
func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	//обработка ошибок
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

// TrainingInfo - возвращает строку с информацией о тренировке: длительность, дистация, скорость, калории
func TrainingInfo(data string, weight, height float64) (string, error) {

	//преобразование данных в кол-во шагов, тип тренировки и продолжительность прогулки, обработка ошибок
	steps, typeTraining, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	if steps <= 0 {
		return "", errors.New("ОШИБКА! - кол-во шагов должно быть больше 0")
	}
	if duration <= 0 {
		return "", errors.New("ОШИБКА! - Время должно быть больше 0")
	}

	//вычисление дистанции и средней скорости
	distance := distance(steps, height)
	meanSpeed := meanSpeed(steps, height, duration)

	var calories float64

	//вычисление потраченных калорий в зависимости от типа тренировки
	switch typeTraining {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		log.Println(err)
		return "", errors.New("неизвестный тип тренировки")
	}

	//возврат строки по формат
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		typeTraining,
		duration.Hours(),
		distance,
		meanSpeed,
		calories), nil
}

// RunningSpentCalories - возвращает потраченные калории при беге в час
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	//обработка ошибок
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("ОШИБКА!!! - кол-во шагов, вес, рост и время должны быть больше 0")
	}

	return (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

// RunningSpentCalories - возвращает потраченные калории при ходьбе в час
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	//обработка ошибок
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("ОШИБКА!!! - кол-во шагов, вес, рост и время должны быть больше 0")
	}

	return (weight * meanSpeed(steps, height, duration) * duration.Minutes() * walkingCaloriesCoefficient) / minInH, nil
}
