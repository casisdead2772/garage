package notifications

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"pasat/apps/api/internal/outbox"
)

// message is the text of one notification. Path leads to the web site and is
// joined with the public address for channels outside it.
type message struct {
	Title string
	Body  string
	// Short is for SMS: one or two parts of 70 letters.
	Short string
	Path  string
	// BookPath leads to services that can do the work. Telegram shows it as a button.
	BookPath string
}

var (
	months   = [...]string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"}
	weekdays = [...]string{"вс", "пн", "вт", "ср", "чт", "пт", "сб"}
)

// longTime is always in the zone of the service: that is where the car has to be.
func longTime(value time.Time, zone *time.Location) string {
	local := value.In(zone)
	return longDay(local) + ", " + local.Format("15:04")
}

func shortTime(value time.Time, zone *time.Location) string {
	return value.In(zone).Format("02.01 в 15:04")
}

// window is the drop-off window of a booking by day. The length comes from the
// current state, because the event has only the start.
func (v visit) window(startsAt time.Time) string {
	until := startsAt.Add(v.DropOffUntil.Sub(v.StartsAt))
	return "с " + startsAt.In(v.Zone).Format("15:04") + " до " + until.In(v.Zone).Format("15:04")
}

// longStart tells when to bring the car.
func (v visit) longStart(startsAt time.Time) string {
	if v.DropOffUntil == nil {
		return longTime(startsAt, v.Zone)
	}
	return longDay(startsAt.In(v.Zone)) + ", привезти " + v.window(startsAt)
}

func (v visit) shortStart(startsAt time.Time) string {
	if v.DropOffUntil == nil {
		return shortTime(startsAt, v.Zone)
	}
	return startsAt.In(v.Zone).Format("02.01") + ", привезти " + v.window(startsAt)
}

// readyDay is the last day of a booking by day.
func (v visit) readyDay() time.Time {
	return v.EndsAt.Add(-time.Nanosecond).In(v.Zone)
}

func longDay(local time.Time) string {
	return fmt.Sprintf("%s, %d %s", weekdays[local.Weekday()], local.Day(), months[local.Month()-1])
}

func longDate(value time.Time) string {
	return fmt.Sprintf("%d %s %d", value.Day(), months[value.Month()-1], value.Year())
}

func bookingsPath(pointID string) string { return "/cabinet/bookings?point_id=" + pointID }

func lines(parts ...string) string {
	result := parts[:0:0]
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return strings.Join(result, "\n")
}

func cut(value string, limit int) string {
	runes := []rune(strings.Join(strings.Fields(value), " "))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit-1]) + "…"
}

// serviceText tells the service what a client did. It names the work and the
// car but not the client: the name and the phone stay in the cabinet.
func serviceText(kind string, event outbox.Visit, v visit) message {
	when, short := v.longStart(event.StartsAt), v.shortStart(event.StartsAt)
	title, sms := "", ""
	body := lines(when, cut(v.ServiceName, 80), cut(v.Vehicle, 80), cut(v.PointName, 80))
	switch kind {
	case outbox.BookingCreated:
		title, sms = "Новая запись", "Новая запись "+short
	case outbox.RequestCreated:
		title, sms = "Новая заявка", "Новая заявка "+short
	case outbox.RequestAccepted:
		title, sms = "Клиент согласился на ваше время", "Клиент согласен: "+short
	case outbox.BookingMoved, outbox.RequestMoved:
		title, sms = "Клиент перенёс запись", "Запись перенесена на "+short
		if kind == outbox.RequestMoved {
			title, sms = "Клиент просит другое время", "Клиент просит время "+short
		}
		if event.PreviousStartsAt != nil {
			body = lines("Стало: "+when, "Было: "+v.longStart(*event.PreviousStartsAt), cut(v.ServiceName, 80), cut(v.Vehicle, 80), cut(v.PointName, 80))
		}
	default:
		title, sms = "Клиент отменил запись", "Клиент отменил запись "+short
	}
	return message{Title: title, Body: body, Short: sms, Path: bookingsPath(v.PointID)}
}

func clientText(kind string, event outbox.Visit, v visit) message {
	when, short := v.longStart(event.StartsAt), v.shortStart(event.StartsAt)
	point := cut(v.PointName, 80)
	pointShort := cut(v.PointName, 30)
	result := message{Body: lines(point, when, cut(v.ServiceName, 80)), Path: "/bookings"}
	reason := ""
	if v.Version == event.Version && strings.TrimSpace(v.Reason) != "" {
		reason = "Комментарий сервиса: " + cut(v.Reason, 300)
	}
	switch kind {
	case outbox.BookingCreated:
		result.Title = "Вы записаны"
	case outbox.BookingExtended:
		result.Title = "Машина будет готова " + longDay(v.readyDay())
		result.Short = pointShort + ": машина будет готова " + v.readyDay().Format("02.01")
		result.Body = lines(point, cut(v.ServiceName, 80), cut(v.Vehicle, 80))
	case outbox.RequestCreated:
		result.Title = "Заявка отправлена"
		result.Body = lines(result.Body, "Сервис подтвердит время или предложит другое.")
	case outbox.RequestConfirmed:
		result.Title, result.Short = "Сервис подтвердил запись", pointShort+": запись подтверждена, "+short
	case outbox.RequestRejected:
		result.Title, result.Short = "Сервис отклонил заявку", pointShort+": заявка на "+short+" отклонена"
		result.Body = lines(result.Body, reason)
	case outbox.RequestProposed:
		result.Title, result.Short = "Сервис предлагает другое время", pointShort+" предлагает "+short+". Ответьте"
		result.Body = lines(result.Body, reason, "Согласитесь или выберите другое время.")
	default:
		result.Title, result.Short = "Сервис отменил запись", pointShort+": запись "+short+" отменена"
		result.Body = lines(result.Body, reason)
	}
	return result
}

// reminderText is written at the moment of sending, because quiet hours can
// move the message to the day of the visit.
func reminderText(v visit, now time.Time) message {
	visitAt, today := v.StartsAt.In(v.Zone), now.In(v.Zone)
	title, visitText := "Визит "+v.longStart(v.StartsAt), "визит в "+visitAt.Format("15:04")
	if v.DropOffUntil != nil {
		visitText = "привезите машину " + v.window(v.StartsAt)
	}
	switch {
	case sameDay(visitAt, today):
		title = "Сегодня " + visitText
	case sameDay(visitAt, today.AddDate(0, 0, 1)):
		title = "Завтра " + visitText
	}
	return message{
		Title: title, Body: lines(cut(v.PointName, 80), v.longStart(v.StartsAt), cut(v.ServiceName, 80)),
		Short: title + ", " + cut(v.PointName, 30), Path: "/bookings",
	}
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

const morningListLimit = 20

func morningText(items []visit) message {
	title := fmt.Sprintf("Сегодня %d %s", len(items), plural(len(items), "визит", "визита", "визитов"))
	list := []string{cut(items[0].PointName, 80)}
	for index, item := range items {
		if index == morningListLimit {
			list = append(list, fmt.Sprintf("и ещё %d", len(items)-morningListLimit))
			break
		}
		line := item.StartsAt.In(item.Zone).Format("15:04")
		if item.DropOffUntil != nil {
			line += "–" + item.DropOffUntil.In(item.Zone).Format("15:04") + " на день"
		}
		if details := strings.TrimSpace(strings.Trim(cut(item.ServiceName, 50)+", "+cut(item.Vehicle, 50), ", ")); details != "" {
			line += " " + details
		}
		list = append(list, line)
	}
	return message{Title: title, Body: lines(list...), Path: bookingsPath(items[0].PointID)}
}

func maintenanceText(item dueReminder) message {
	soon, due := "Скоро пора: ", "Пора: "
	if item.Document {
		soon, due = "Скоро закончится: ", "Закончился срок: "
	}
	title := soon + cut(item.Title, 100)
	if item.Stage == stageDue {
		title = due + cut(item.Title, 100)
	}
	date, odometer := "", ""
	if item.DueDate != "" {
		if value, err := time.Parse(time.DateOnly, item.DueDate); err == nil {
			date = "Срок: " + longDate(value)
		}
	}
	if item.DueKm != nil {
		odometer = "Пробег: " + thousands(*item.DueKm) + " км"
	}
	result := message{Title: title, Body: lines(cut(item.Vehicle, 80), date, odometer), Path: "/garage?vehicle=" + item.VehicleID}
	if item.Work != "" {
		result.BookPath = "/?" + url.Values{"q": {item.Work}, "car_make": {item.Vehicle}}.Encode()
	}
	return result
}

func thousands(value int) string {
	digits := strconv.Itoa(value)
	for index := len(digits) - 3; index > 0; index -= 3 {
		digits = digits[:index] + "\u00a0" + digits[index:]
	}
	return digits
}

func plural(count int, one, few, many string) string {
	switch {
	case count%10 == 1 && count%100 != 11:
		return one
	case count%10 >= 2 && count%10 <= 4 && (count%100 < 12 || count%100 > 14):
		return few
	default:
		return many
	}
}
