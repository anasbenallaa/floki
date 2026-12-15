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
	// Required is for the one that the law of the country asks for, like the SIREN of a company in France.
	Required bool `json:"required"`

	// Without a pattern, every country writes it in its own way.
	pattern *regexp.Regexp
	// valid is a second check for a number that has the right shape, like the one of its last digit.
	valid func(number string) bool
}

func identifierOf(key, label, example string, pattern *regexp.Regexp) ClientIdentifier {
	return ClientIdentifier{Key: key, Label: label, Example: example, pattern: pattern}
}

// Parse returns the number like it's written in the example, or false when it isn't one.
func (i ClientIdentifier) Parse(text string) (number string, ok bool) {
	if i.pattern == nil {
		return text, len(text) <= 50
	}

	number = strings.ToUpper(strings.Join(strings.Fields(text), ""))

	if !i.pattern.MatchString(number) {
		return number, false
	}

	return number, i.valid == nil || i.valid(number)
}

// luhn is how the digits of a SIREN are checked: doubling every second one from the right adds up to a multiple of 10.
func luhn(number string) bool {
	sum := 0
	for i := range len(number) {
		digit := int(number[len(number)-1-i] - '0')
		if i%2 == 1 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}

	return sum%10 == 0
}

// isSIRENOrSIRET checks the SIREN that a number of 9 or 14 digits starts with, and accepts the one of La Poste's head
// office as well, which doesn't add up. Its 5 last digits, for the establishment, aren't checked.
func isSIRENOrSIRET(number string) bool {
	siren := number[:9]

	return luhn(siren) || siren == "356000000"
}

// SIREN is the 9 digits that a SIREN or a SIRET starts with.
func SIREN(number string) string {
	if len(number) != 9 && len(number) != 14 {
		return ""
	}

	return number[:9]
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
	cin     = identifierOf("cin", "CIN", "AB123456", regexp.MustCompile(`^[A-Z]{1,2}\d{3,7}[A-Z]?$`))
	ice     = identifierOf("ice", "ICE", "001234567000089", regexp.MustCompile(`^\d{15}$`))
	fiscal  = identifierOf("fiscal_id", "IF", "12345678", regexp.MustCompile(`^\d{1,10}$`))
	rc      = identifierOf("trade_register", "RC", "12345", regexp.MustCompile(`^\d{1,10}$`))
	cnss    = identifierOf("cnss", "CNSS", "1234567", regexp.MustCompile(`^\d{1,10}$`))
	patente = identifierOf("patente", "Patente", "12345678", regexp.MustCompile(`^\d{1,10}$`))
	rib     = identifierOf("rib", "Bank account (RIB)", "022780000012345678901234", regexp.MustCompile(`^\d{24}$`))

	ein = identifierOf("ein", "EIN", "12-3456789", regexp.MustCompile(`^\d{2}-\d{7}$`))

	// sirenOrSiret is the registration number of a company in France, which is the one that invoices to them have to
	// say the SIREN of. A SIRET is a SIREN with the 5 digits of the establishment.
	sirenOrSiret = ClientIdentifier{
		Key: "registration_number", Label: "SIREN / SIRET", Example: "947790051 or 94779005100033", Required: true,
		pattern: regexp.MustCompile(`^(\d{9}|\d{14})$`), valid: isSIRENOrSIRET,
	}

	vat  = identifierOf("vat_number", "VAT number", "FR12345678901", regexp.MustCompile(`^[A-Z]{2}[A-Z0-9.*+-]{2,18}$`))
	iban = identifierOf("iban", "Bank account (IBAN)", "FR7612345678901234567890123", regexp.MustCompile(`^[A-Z]{2}\d{2}[A-Z0-9]{11,30}$`))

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
		Countries:  []string{"FR"},
		Individual: []ClientIdentifier{idNumber, iban},
		Company:    []ClientIdentifier{sirenOrSiret, vat, iban},
	},
	{
		Countries: strings.Fields(`
			AD AL AT BA BE BG CH CY CZ DE DK EE ES FI GB GR HR HU IE IS IT LI LT LU LV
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
