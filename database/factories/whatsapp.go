package factories

import (
	"fmt"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var WhatsappClient = factory.New(func(fake *factory.Faker) models.WhatsappClient {
	return models.WhatsappClient{Name: fake.Company()}
}).For("user", User)

// WhatsappNumber is a linked number. Give it the user of its client with For("user", ...) too.
var WhatsappNumber = factory.New(func(fake *factory.Faker) models.WhatsappNumber {
	return models.WhatsappNumber{
		Name:      fake.Company(),
		SessionID: "floki-" + fake.UUID(),
		Status:    models.NumberConnected,
		Phone:     new(fmt.Sprintf("2126%08d", fake.Number(0, 99999999))),
	}
})

var WhatsappChat = factory.New(func(fake *factory.Faker) models.WhatsappChat {
	return models.WhatsappChat{ChatJID: fmt.Sprintf("2126%08d@s.whatsapp.net", fake.Number(0, 99999999)), Name: new(fake.Name())}
})

// WhatsappMessage is a message that the number sent. Give it its number and its chat with For.
var WhatsappMessage = factory.New(func(fake *factory.Faker) models.WhatsappMessage {
	return models.WhatsappMessage{
		Direction: models.MessageOut,
		Body:      fake.Sentence(),
		Kind:      "text",
		SentAt:    fake.Past(24 * time.Hour),
		Status:    models.MessageSent,
	}
})
