package mcpservers

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/model"

	"app/handlers/clients"
	"app/models"
)

var clientTypes = []string{string(models.Individual), string(models.Company)}
var clientStatuses = []string{string(models.ActiveClient), string(models.FlaggedClient), string(models.InactiveClient)}

func clientProperties() map[string]any {
	return map[string]any{
		"type":    text("individual or company.", clientTypes...),
		"status":  text("active by default.", clientStatuses...),
		"name":    text("The client's name."),
		"country": text("The country as two letters, like MA, FR or US."),
		"identifiers": map[string]any{"type": "object", "description": "The client's numbers by their key, like " +
			"registration_number for the SIREN or SIRET of a company in France, or ice for Morocco.",
			"additionalProperties": map[string]any{"type": "string"}},
		"email":    text("The client's email."),
		"phone":    text("The client's phone."),
		"address":  text("The street address."),
		"city":     text("The city."),
		"state":    text("For the United States: the state's two letters, like NY."),
		"zip_code": text("The postal code."),
	}
}

func describeClient(c models.Client) map[string]any {
	return map[string]any{
		"id": c.ID, "type": c.Type, "status": c.Status, "name": c.Name, "country": c.Country,
		"identifiers": c.Identifiers.V, "email": c.Email, "phone": c.Phone, "address": c.Address,
		"city": c.City, "state": c.State, "zip_code": c.ZipCode, "currency": c.Currency(),
	}
}

func clientLines(form *clients.SaveClient) []Line {
	lines := []Line{line("Name", form.Name), line("Type", form.Type), line("Status", form.Status), line("Country", form.Country)}
	keys := slices.Sorted(maps.Keys(form.Identifiers))
	for _, key := range keys {
		if value := form.Identifiers[key]; value != nil && *value != "" {
			lines = append(lines, line(key, *value))
		}
	}
	pairs := []struct {
		label string
		value *string
	}{{"Email", form.Email}, {"Phone", form.Phone}, {"Address", form.Address}, {"City", form.City},
		{"State", form.State}, {"Postal code", form.ZipCode}}
	for _, pair := range pairs {
		if pair.value != nil && *pair.value != "" {
			lines = append(lines, line(pair.label, *pair.value))
		}
	}

	return lines
}

// clientForm reads a client from the arguments, with the checks of the client form.
func clientForm(r *mcp.Request) (*clients.SaveClient, string, error) {
	var form clients.SaveClient
	if status, ok := r.Arguments()["status"]; !ok || status == nil || status == "" {
		arguments := maps.Clone(r.Arguments())
		arguments["status"] = models.ActiveClient
		r = mcp.NewRequest(r, arguments)
	}
	if err := r.ValidateInto(&form); err != nil {
		problem, err := invalid(err, "Nothing was saved.")

		return nil, problem, err
	}
	if err := form.MissingIdentifier(); err != nil {
		problem, err := invalid(err, "Nothing was saved.")

		return nil, problem, err
	}

	return &form, "", nil
}

type CreateClient struct{}

func (CreateClient) Description() string {
	return "Adds a client, with the same checks as the client form, like the SIREN or SIRET of a company in France." +
		confirmHelp
}

func (CreateClient) Schema() mcp.Schema {
	return confirming(object(clientProperties(), "type", "name", "country"))
}

func (CreateClient) Handle(r *mcp.Request) (*mcp.Response, error) { return gate(r, CreateClient{}) }

func (CreateClient) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	form, problem, err := clientForm(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}
	if form.Status == "" {
		form.Status = models.ActiveClient
	}

	return append([]Line{line("Action", "Add a client")}, clientLines(form)...), maps.Clone(r.Arguments()), "", nil
}

func (CreateClient) Apply(r *mcp.Request) (map[string]any, string, error) {
	form, problem, err := clientForm(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}
	if form.Status == "" {
		form.Status = models.ActiveClient
	}

	var client models.Client
	form.Fill(&client)
	if err := model.CreateRelated(r, models.CurrentUser(r), &client, "clients"); err != nil {
		return nil, "", err
	}

	return map[string]any{"added": describeClient(client)}, "", nil
}

type UpdateClient struct{}

func (UpdateClient) Description() string {
	return "Changes a saved client. Give its id from list-clients, and only the fields to change; the others stay as " +
		"they are. The same checks as the client form apply." + confirmHelp
}

func (UpdateClient) Schema() mcp.Schema {
	properties := clientProperties()
	properties["id"] = property("integer", "The client, from list-clients.")

	return confirming(object(properties, "id"))
}

func (UpdateClient) Handle(r *mcp.Request) (*mcp.Response, error) { return gate(r, UpdateClient{}) }

func findClient(r *mcp.Request) (models.Client, string, error) {
	id, _ := r.Arguments()["id"].(float64)
	found, err := model.Related[models.Client](models.CurrentUser(r), "clients").WhereEq("id", int64(id)).Limit(1).Get(r)
	if err != nil {
		return models.Client{}, "", err
	}
	if len(found) == 0 {
		return models.Client{}, fmt.Sprintf("There's no client with the id %d.", int64(id)), nil
	}

	return found[0], "", nil
}

// mergedClient puts the changes over the client as it is saved.
func mergedClient(r *mcp.Request) (*clients.SaveClient, models.Client, string, error) {
	client, problem, err := findClient(r)
	if err != nil || problem != "" {
		return nil, client, problem, err
	}

	current := map[string]any{
		"type": client.Type, "status": client.Status, "name": client.Name, "country": client.Country,
		"identifiers": client.Identifiers.V, "email": client.Email, "phone": client.Phone, "address": client.Address,
		"city": client.City, "state": client.State, "zip_code": client.ZipCode,
	}
	for key, value := range r.Arguments() {
		if key != "id" && key != "confirm" {
			current[key] = value
		}
	}
	encoded, err := json.Marshal(current)
	if err != nil {
		return nil, client, "", err
	}
	var merged map[string]any
	if err := json.Unmarshal(encoded, &merged); err != nil {
		return nil, client, "", err
	}

	form, problem, err := clientForm(mcp.NewRequest(r, merged))

	return form, client, problem, err
}

func (UpdateClient) Preview(r *mcp.Request) ([]Line, map[string]any, string, error) {
	form, client, problem, err := mergedClient(r)
	if err != nil || problem != "" {
		return nil, nil, problem, err
	}

	lines := append([]Line{line("Action", "Change the client "+client.Name)}, clientLines(form)...)

	return lines, maps.Clone(r.Arguments()), "", nil
}

func (UpdateClient) Apply(r *mcp.Request) (map[string]any, string, error) {
	form, client, problem, err := mergedClient(r)
	if err != nil || problem != "" {
		return nil, problem, err
	}

	form.Fill(&client)
	if err := model.Save(r, &client); err != nil {
		return nil, "", err
	}

	return map[string]any{"saved": describeClient(client)}, "", nil
}

type GetClient struct{ readOnly }

func (GetClient) Description() string {
	return "Gets one saved client with its details and numbers, by id or by name."
}

func (GetClient) Schema() mcp.Schema {
	return object(map[string]any{
		"id":   property("integer", "The client."),
		"name": text("Part of the client's name, when the id isn't known."),
	})
}

func (GetClient) Handle(r *mcp.Request) (*mcp.Response, error) {
	query := model.Related[models.Client](models.CurrentUser(r), "clients")
	if id, ok := r.Arguments()["id"].(float64); ok {
		query = query.WhereEq("id", int64(id))
	} else if name := strings.TrimSpace(r.String("name")); name != "" {
		query = query.WhereRaw("lower(name) LIKE ?", "%"+strings.ToLower(name)+"%")
	} else {
		return mcp.Error("Give the id or the name of the client."), nil
	}

	found, err := query.OrderBy("id").Limit(10).Get(r)
	if err != nil {
		return nil, err
	}
	list := []map[string]any{}
	for _, client := range found {
		list = append(list, describeClient(client))
	}

	return mcp.Structured(map[string]any{"clients": list}), nil
}
