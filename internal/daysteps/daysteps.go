package daysteps

import (
	"errors"
	"fmt"
	"log"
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

// parsePackage - преобразование данныех в кол-во шагов и продолжительность прогулки
func parsePackage(data string) (int, time.Duration, error) {

	//деление строки на слайсы, обработка ошибок
	dataParse := strings.Split(data, ",")
	if len(dataParse) != 2 {
		return 0, 0, errors.New("ОШИБКА! - неверный формат данных")
	}

	//преобразование кол-во шагов в int, обработка ошибок
	steps, err := strconv.Atoi(dataParse[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, errors.New("ОШИБКА! - кол-во шагов должно быть больше 0")
	}

	//преобразование проддолжительности в time.Duration, обработка ошибок
	duration, err := time.ParseDuration(dataParse[1])
	if err != nil {
		return 0, 0, err
	}
	if duration <= 0 {
		return 0, 0, errors.New("ОШИБКА! - время должно быть больше 0")
	}

	return steps, duration, nil
}

// DayActionInfo - возвращает строку с информацие: кол-во шагов, дистанция, потраченных калорий
func DayActionInfo(data string, weight, height float64) string {

	//деление строки на слайсы, обработка ошибок
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if duration <= 0 {
		log.Println("ОШИБКА! - время должно быть больше 0")
		return ""
	}
	if steps <= 0 {
		log.Println("ОШИБКА! - кол-во шагов должно быть больше 0")
		return ""
	}

	//вычисление дистанции в км
	distance := (float64(steps) * stepLength) / mInKm

	//вычисление потраченных калорий
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	//возврат строки в указанном формате
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distance,
		calories)
}
