package api

// самое главное - правило повторения!
import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// сравниваем только даты (без времени)
func afterNow(a, b time.Time) bool {
	a = time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	b = time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return a.After(b)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	// парсим дату time.Time
	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", err
	}

	// если repeat пустой - то новой даты нет
	if repeat == "" {
		return "", errors.New("no repeat rule")
	}

	// разбиваем правило Split
	parts := strings.Split(repeat, " ")

	// основной свич
	switch parts[0] {

	case "d":

		// проверяем формат
		if len(parts) != 2 {
			return "", errors.New("invalid d format")
		}

		// d 7 - каждые 7 дней
		days, err := strconv.Atoi(parts[1])
		if err != nil || days <= 0 || days > 400 {
			return "", errors.New("invalid interval days")
		}

		// двигаем дату вперёд
		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}

		return date.Format("20060102"), nil

	case "y":
		// каждый год
		if len(parts) != 1 {
			return "", errors.New("invalid format year")
		}
		for {

			// двигаем дату
			next := date.AddDate(1, 0, 0)

			// fix 29 февраля
			if next.Day() != date.Day() {
				next = time.Date(next.Year(), 3, 1, 0, 0, 0, 0, time.UTC)
			}

			date = next

			// проверяем текущую дату
			if afterNow(date, now) {
				break
			}
		}

		return date.Format("20060102"), nil

	case "w":
		// дни недели (w 1, 2, 3)
		if len(parts) != 2 {
			return "", errors.New("invalid weekday")
		}

		// массив дней недели
		var days [8]bool

		// заполняем массив
		for _, d := range strings.Split(parts[1], ",") {
			n, err := strconv.Atoi(d)
			if err != nil || n < 1 || n > 7 {
				return "", errors.New("invalid weekday")
			}
			days[n] = true // отмечаем разрешённый день
		}

		// теперь по правилу, идём день за днём
		for {

			// двигаем дату
			date = date.AddDate(0, 0, 1)

			// Sunday in GO its 0, we did Sunday=7
			wd := int(date.Weekday())
			if wd == 0 {
				wd = 7
			}

			// если день подходит и он уже после now - выходим
			if days[wd] && afterNow(date, now) {
				break
			}
		}

		return date.Format("20060102"), nil

	case "m":
		// дни месяца
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("invalid month format")
		}

		// массив дней месяца
		var day [32]bool

		// массив месяцев (1 - 12)
		var month [13]bool

		// обработка дней
		for _, d := range strings.Split(parts[1], ",") {
			// специальные значения
			if d == "-1" || d == "-2" {
				continue
			}

			n, err := strconv.Atoi(d)
			if err != nil || n < 1 || n > 31 {
				return "", errors.New("invalid day in month")
			}
			day[n] = true // отмечаем день
		}

		// обрабатывем месяцы
		if len(parts) == 3 {
			// если месяцы указаны
			for _, m := range strings.Split(parts[2], ",") {
				n, err := strconv.Atoi(m)
				if err != nil || n < 1 || n > 12 {
					return "", errors.New("invalid month")
				}
				month[n] = true // отмечаем месяц
			}
		} else {
			// если не указаны месяца
			for i := 1; i <= 12; i++ {
				month[i] = true // также отмечаем
			}
		}

		// перебиравем даты
		for {

			// двигаем дату
			date = date.AddDate(0, 0, 1)

			// убираем излишние символы
			y, m, d := date.Date()

			// делаем проверку месяца
			if !month[int(m)] {
				continue
			}

			lastDay := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()

			ok := false

			if day[d] {
				ok = true
			}

			// -1 (last day)
			if strings.Contains(parts[1], "-1") && d == lastDay {
				ok = true
			}

			// -2 (предпоследний)
			if strings.Contains(parts[1], "-2") && d == lastDay-1 {
				ok = true
			}

			// если совпало - то мы нашли дату
			if ok && afterNow(date, now) {
				break
			}
		}
		// возвращаем строку
		return date.Format("20060102"), nil
	}
	// возвращаем error
	return "", errors.New("invalid repeat format")
}
