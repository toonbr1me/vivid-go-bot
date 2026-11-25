package storage

// StatsPeriod is shared by the bot and the admin dashboard. Zero days means all history.
type StatsPeriod struct {
	Key   string
	Label string
	Days  int
}

func StatsPeriods() []StatsPeriod {
	return []StatsPeriod{
		{"1d", "1 день", 1},
		{"7d", "Неделя", 7},
		{"30d", "Месяц", 30},
		{"90d", "3 месяца", 90},
		{"all", "Всё время", 0},
	}
}

func ParseStatsPeriod(key string) StatsPeriod {
	for _, p := range StatsPeriods() {
		if p.Key == key {
			return p
		}
	}
	return StatsPeriods()[1]
}
