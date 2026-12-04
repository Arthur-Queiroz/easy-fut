package matches

import "time"

// NextMondayNoon calcula o encerramento padrão da votação: próxima segunda-feira
// às 12:00 no horário de São Paulo, estritamente após `from`.
func NextMondayNoon(from time.Time) time.Time {
	loc := saoPauloLocation()
	local := from.In(loc)

	daysUntilMonday := (int(time.Monday) - int(local.Weekday()) + 7) % 7
	candidate := time.Date(local.Year(), local.Month(), local.Day()+daysUntilMonday, 12, 0, 0, 0, loc)
	if !candidate.After(local) {
		candidate = candidate.AddDate(0, 0, 7)
	}
	return candidate
}

// ParseMatchEndSP interpreta data (YYYY-MM-DD) e horário (HH:MM ou HH:MM:SS) no
// fuso de São Paulo.
func ParseMatchEndSP(matchDate, endTime string) (time.Time, error) {
	loc := saoPauloLocation()
	layout := "2006-01-02 15:04"
	if len(endTime) > 5 {
		layout = "2006-01-02 15:04:05"
	}
	return time.ParseInLocation(layout, matchDate+" "+endTime, loc)
}

func saoPauloLocation() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("America/Sao_Paulo", -3*3600)
}
