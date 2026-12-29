package mcpservers

import (
	"fmt"
	"maps"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func findNumbers(r *mcp.Request) ([]models.WhatsappNumber, error) {
	return model.Query[models.WhatsappNumber]().WhereEq("user_id", models.CurrentUser(r).ID).
		With("whatsapp_client").OrderBy("id").Get(r)
}

func describeNumber(n models.WhatsappNumber) map[string]any {
	described := map[string]any{"id": n.ID, "name": n.Name, "status": n.Status, "phone": n.Phone,
		"display_name": n.DisplayName, "error": n.Error, "last_seen_at": n.LastSeenAt}
	if n.WhatsappClient != nil {
		described["client"] = n.WhatsappClient.Name
	}

	return described
}

// pairing is a number with its QR code, for the chat to show while it waits to be scanned.
func pairing(r *mcp.Request, id int64) (map[string]any, error) {
	found, err := model.Query[models.WhatsappNumber]().WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("id", id).With("whatsapp_client").Limit(1).Get(r)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	number := found[0]
	var problem string
	if number.Status != models.NumberConnected {
		if err := actions.RefreshNumber(r, &number); err != nil {
			problem = "WhatsApp couldn't be reached to refresh the QR code."
		}
	}
	described := describeNumber(number)
	if number.Status != models.NumberConnected {
		described["qr_image"] = number.QRImage
		described["qr_expires_at"] = number.QRExpiresAt
		described["pair_code"] = number.PairCode
	}
	if problem != "" {
		described["problem"] = problem
	}

	return described, nil
}

func numberByID(r *mcp.Request) (models.WhatsappNumber, string, error) {
	id, _ := r.Arguments()["id"].(float64)
	found, err := model.Query[models.WhatsappNumber]().WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("id", int64(id)).Limit(1).Get(r)
	if err != nil {
		return models.WhatsappNumber{}, "", err
	}
	if len(found) == 0 {
		return models.WhatsappNumber{}, fmt.Sprintf("There's no WhatsApp number with the id %d.", int64(id)), nil
	}

	return found[0], "", nil
}

type ListWhatsAppNumbers struct{ readOnly }

func (ListWhatsAppNumbers) Description() string {
	return "Lists the WhatsApp numbers and whether each one is connected."
}

func (ListWhatsAppNumbers) Schema() mcp.Schema { return object(map[string]any{}) }

func (ListWhatsAppNumbers) Handle(r *mcp.Request) (*mcp.Response, error) {
	found, err := findNumbers(r)
	if err != nil {
		return nil, err
	}
	list := []map[string]any{}
	for _, n := range found {
		list = append(list, describeNumber(n))
	}
	clients, err := model.Related[models.WhatsappClient](models.CurrentUser(r), "whatsapp_clients").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	listed := []map[string]any{}
	for _, c := range clients {
		listed = append(listed, map[string]any{"id": c.ID, "name": c.Name})
	}

	return mcp.Structured(map[string]any{"numbers": list, "whatsapp_clients": listed}), nil
}

type GetWhatsAppNumber struct{ readOnly }

func (GetWhatsAppNumber) Description() string {
	return "Gets the status of one WhatsApp number, and its QR code while it waits to be scanned. The chat shows the " +
		"QR code and refreshes it until the number is connected."
}

func (GetWhatsAppNumber) Schema() mcp.Schema {
	return object(map[string]any{"id": property("integer", "The number, from list-whatsapp-numbers.")}, "id")
}

func (GetWhatsAppNumber) Handle(r *mcp.Request) (*mcp.Response, error) {
	number, problem, err := numberByID(r)
	if err != nil || problem != "" {
		return mcp.Error(problem), err
	}
	described, err := pairing(r, number.ID)
	if err != nil {
		return nil, err
	}

	return mcp.Structured(described), nil
}

type AddWhatsAppNumber struct{}

func (AddWhatsAppNumber) Description() string {
	return "Adds a WhatsApp number to a WhatsApp client and starts pairing it, so the chat can show its QR code. " +
		"Give the WhatsApp client by id or name, from list-whatsapp-numbers." + confirmHelp
}

func (AddWhatsAppNumber) Schema() mcp.Schema {
	return confirming(object(map[string]any{
		"name":      text("A name for the number."),
		"client_id": property("integer", "The WhatsApp client."),
		"client":    text("The WhatsApp client's name, when the id isn't known."),
	}, "name"))
}

func (AddWhatsAppNumber) Handle(r *mcp.Request) (*mcp.Response, error) {
	return gate(r, AddWhatsAppNumber{})
}

func whatsappClient(r *mcp.Request) (models.WhatsappClient, string, string, error) {
	name := strings.TrimSpace(r.String("name"))
	if name == "" || len(name) > 255 {
		return models.WhatsappClient{}, "", "name is needed, up to 255 characters. Nothing was saved.", nil
	}
	clients, err := model.Related[models.WhatsappClient](models.CurrentUser(r), "whatsapp_clients").OrderBy("id").Get(r)
	if err != nil {
		return models.WhatsappClient{}, "", "", err
	}
	if len(clients) == 0 {
		return models.WhatsappClient{}, "", "There's no WhatsApp client yet. Add one on the WhatsApp page first.", nil
	}
	id, hasID := r.Arguments()["client_id"].(float64)
	wanted := strings.ToLower(strings.TrimSpace(r.String("client")))
	for _, c := range clients {
		if (hasID && c.ID == int64(id)) || (!hasID && wanted != "" && strings.EqualFold(c.Name, wanted)) {
			return c, name, "", nil
		}
	}
	if !hasID && wanted == "" && len(clients) == 1 {
		return clients[0], name, "", nil
	}

	return models.WhatsappClient{}, "", "Say which WhatsApp client, by client_id or client. Nothing was saved.", nil
}

func (AddWhatsAppNumber) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	client, name, problem, err := whatsappClient(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}

	return []Line{line("Action", "Add a WhatsApp number"), line("Name", name), line("WhatsApp client", client.Name)},
		maps.Clone(r.Arguments()), "", nil
}

func (AddWhatsAppNumber) Apply(r *mcp.Request) (map[string]any, string, error) {
	client, name, problem, err := whatsappClient(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}
	number := models.WhatsappNumber{UserID: client.UserID, Name: name, SessionID: actions.NewSessionID(), Status: models.NumberPending}
	if err := model.CreateRelated(r, &client, &number, "numbers"); err != nil {
		return nil, "", err
	}
	result := map[string]any{}
	if err := actions.PairNumber(r, &number, ""); err != nil {
		result["problem"] = "The number was added, but pairing couldn't start. Start pairing again."
	}
	described, err := pairing(r, number.ID)
	if err != nil {
		return nil, "", err
	}
	maps.Copy(result, map[string]any{"added": described})

	return result, "", nil
}

type StartWhatsAppPairing struct{}

func (StartWhatsAppPairing) Description() string {
	return "Starts pairing a WhatsApp number again, with a new QR code that the chat shows until it's scanned." + confirmHelp
}

func (StartWhatsAppPairing) Schema() mcp.Schema {
	return confirming(object(map[string]any{"id": property("integer", "The number, from list-whatsapp-numbers.")}, "id"))
}

func (StartWhatsAppPairing) Handle(r *mcp.Request) (*mcp.Response, error) {
	return gate(r, StartWhatsAppPairing{})
}

func (StartWhatsAppPairing) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	number, problem, err := numberByID(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}
	if number.Status == models.NumberConnected {
		return nil, nil, "This number is connected already.", nil
	}

	return []Line{line("Action", "Start pairing a WhatsApp number"), line("Number", number.Name), line("Status", number.Status)},
		maps.Clone(r.Arguments()), "", nil
}

func (StartWhatsAppPairing) Apply(r *mcp.Request) (map[string]any, string, error) {
	number, problem, err := numberByID(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}
	if number.Status == models.NumberConnected {
		return nil, "This number is connected already.", nil
	}
	result := map[string]any{}
	if err := actions.PairNumber(r, &number, ""); err != nil {
		result["problem"] = "Pairing couldn't start. Try again."
	}
	described, err := pairing(r, number.ID)
	if err != nil {
		return nil, "", err
	}
	result["number"] = described

	return result, "", nil
}

func (ListWhatsAppNumbers) Name() string  { return "list-whatsapp-numbers" }
func (GetWhatsAppNumber) Name() string    { return "get-whatsapp-number" }
func (AddWhatsAppNumber) Name() string    { return "add-whatsapp-number" }
func (StartWhatsAppPairing) Name() string { return "start-whatsapp-pairing" }
