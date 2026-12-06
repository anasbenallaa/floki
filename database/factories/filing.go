package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Filing = factory.New(func(fake *factory.Faker) models.Filing {
	return models.Filing{
		Deadline: models.AnnualReportDeadline,
		Year:     2027,
		FiledOn:  date.Date{Year: 2027, Month: time.August, Day: 20},
	}
})
