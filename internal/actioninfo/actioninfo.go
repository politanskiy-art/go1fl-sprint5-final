package actioninfo

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func ParseStepsAndDuration(stepsText, durationText string) (int, time.Duration, error) {
	steps, err := strconv.Atoi(stepsText)
	if err != nil {
		return 0, 0, fmt.Errorf("неверное количество шагов: %w", err)
	}
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть положительным")
	}
	duration, err := time.ParseDuration(durationText)
	if err != nil {
		return 0, 0, fmt.Errorf("неверная длительность: %w", err)
	}
	if duration <= 0 {
		return 0, 0, errors.New("длительность должна быть положительной")
	}
	return steps, duration, nil
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Print(err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Print(err)
			continue
		}
		// ActionInfo может вернуть строку с переносом. Оставляем ровно один перенос между записями.
		fmt.Println(strings.TrimSuffix(info, "\n"))
	}
}
