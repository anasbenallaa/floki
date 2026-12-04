package factories

import (
	"go.laravel.com/factory"

	"app/models"
	"app/uptimekuma"
)

var MonitorCheck = factory.New(func(fake *factory.Faker) models.MonitorCheck {
	return models.MonitorCheck{
		Monitor:      "1",
		Status:       uptimekuma.Up,
		ResponseTime: new(10.0),
	}
})
