package models

import (
	"regexp"
	"slices"
	"strings"
)

// ClientIdentifier is a number that some clients have, like the one of their identity card.
type ClientIdentifier struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Example string `json:"example"`

	// Without a pattern, every country writes it in its own way.
	pattern *regexp.Regexp
}

// Parse returns the number like it's written in the example, or false when it isn't one.
func (i ClientIdentifier) Parse(text string) (number string, ok bool) {
	if i.pattern == nil {
		return text, len(text) <= 50
	}

	number = strings.ToUpper(strings.Join(strings.Fields(text), ""))

	return number, i.pattern.MatchString(number)
}

func (i ClientIdentifier) isAccount() bool {
	return i.Key == rib.Key || i.Key == iban.Key || i.Key == bankAccount.Key
}

// onInvoice leaves out labels like "VAT number", which would be in English on every invoice.
func (i ClientIdentifier) onInvoice(number string) string {
	if isAbbreviation := i.Label == strings.ToUpper(i.Label); !isAbbreviation {
		return number
	}

	return i.Label + " " + number
}

// ClientRegion is where clients have the same identifiers.
type ClientRegion struct {
	Countries  []string           `json:"countries"`
	Individual []ClientIdentifier `json:"individual"`
	Company    []ClientIdentifier `json:"company"`
}

var (
	cin     = ClientIdentifier{"cin", "CIN", "AB123456", regexp.MustCompile(`^[A-Z]{1,2}\d{3,7}[A-Z]?$`)}
	ice     = ClientIdentifier{"ice", "ICE", "001234567000089", regexp.MustCompile(`^\d{15}$`)}
	fiscal  = ClientIdentifier{"fiscal_id", "IF", "12345678", regexp.MustCompile(`^\d{1,10}$`)}
	rc      = ClientIdentifier{"trade_register", "RC", "12345", regexp.MustCompile(`^\d{1,10}$`)}
	cnss    = ClientIdentifier{"cnss", "CNSS", "1234567", regexp.MustCompile(`^\d{1,10}$`)}
	patente = ClientIdentifier{"patente", "Patente", "12345678", regexp.MustCompile(`^\d{1,10}$`)}
	rib     = ClientIdentifier{"rib", "Bank account (RIB)", "022780000012345678901234", regexp.MustCompile(`^\d{24}$`)}

	ein = ClientIdentifier{"ein", "EIN", "12-3456789", regexp.MustCompile(`^\d{2}-\d{7}$`)}

	vat  = ClientIdentifier{"vat_number", "VAT number", "FR12345678901", regexp.MustCompile(`^[A-Z]{2}[A-Z0-9.*+-]{2,18}$`)}
	iban = ClientIdentifier{"iban", "Bank account (IBAN)", "FR7612345678901234567890123", regexp.MustCompile(`^[A-Z]{2}\d{2}[A-Z0-9]{11,30}$`)}

	idNumber     = ClientIdentifier{Key: "id_number", Label: "ID or tax number"}
	taxID        = ClientIdentifier{Key: "tax_id", Label: "Tax ID"}
	registration = ClientIdentifier{Key: "registration_number", Label: "Registration number"}
	bankAccount  = ClientIdentifier{Key: "bank_account", Label: "Bank account"}
)

// ClientRegions ends with the one for every other country.
var ClientRegions = []ClientRegion{
	{
		Countries:  []string{"MA"},
		Individual: []ClientIdentifier{cin, rib},
		Company:    []ClientIdentifier{ice, fiscal, rc, cnss, patente, rib},
	},
	{
		Countries:  []string{"US"},
		Individual: []ClientIdentifier{bankAccount},
		Company:    []ClientIdentifier{ein, bankAccount},
	},
	{
		Countries: strings.Fields(`
			AD AL AT BA BE BG CH CY CZ DE DK EE ES FI FR GB GR HR HU IE IS IT LI LT LU LV
			MC MD ME MK MT NL NO PL PT RO RS SE SI SK SM UA VA`),
		Individual: []ClientIdentifier{idNumber, iban},
		Company:    []ClientIdentifier{vat, registration, iban},
	},
	{
		Countries:  []string{},
		Individual: []ClientIdentifier{idNumber, bankAccount},
		Company:    []ClientIdentifier{taxID, registration, bankAccount},
	},
}

// ClientIdentifiers returns the ones to ask for, with the most important first.
func ClientIdentifiers(kind ClientType, country string) []ClientIdentifier {
	region := ClientRegions[len(ClientRegions)-1]
	if i := slices.IndexFunc(ClientRegions, func(r ClientRegion) bool { return slices.Contains(r.Countries, country) }); i >= 0 {
		region = ClientRegions[i]
	}

	if kind == Company {
		return region.Company
	}

	return region.Individual
}
