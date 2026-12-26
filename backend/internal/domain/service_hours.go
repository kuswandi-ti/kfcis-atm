package domain

// ServiceHoursRow is one configured weekday, numbered Monday=1 to Sunday=7.
type ServiceHoursRow struct {
	Day          int
	OpenSeconds  int
	CloseSeconds int
}
