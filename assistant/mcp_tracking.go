package assistant

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"go.laravel.com/ai"

	"app/mcpclient"
)

type trackedOperation struct {
	Kind string `json:"kind"`
	ID   any    `json:"id"`
}

type operationCheck struct {
	Operation trackedOperation `json:"operation"`
	Tool      string           `json:"tool"`
	Arguments map[string]any   `json:"arguments"`
	Done      bool             `json:"done,omitzero"`
}

type operationTracking struct {
	Checks []operationCheck `json:"checks"`
}

func normalizeKey(key string) string {
	return strings.Map(func(r rune) rune {
		if r == '_' || r == '-' || r == ' ' {
			return -1
		}

		return unicode.ToLower(r)
	}, key)
}

func wordsOf(text string) []string {
	var b strings.Builder
	var previous rune
	for _, r := range text {
		if unicode.IsUpper(r) && unicode.IsLower(previous) {
			b.WriteRune(' ')
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(' ')
		}
		previous = r
	}

	return strings.Fields(b.String())
}

func hasWord(words []string, candidates ...string) bool {
	for _, word := range words {
		if slices.Contains(candidates, word) {
			return true
		}
	}

	return false
}

var operationKinds = []string{"deployment", "job", "task", "operation", "execution", "build"}

func operationKind(key string) string {
	key = normalizeKey(key)
	for _, kind := range operationKinds {
		if key == kind+"uuid" || key == kind+"id" {
			return kind
		}
	}

	return ""
}

func identifier(value any) (any, bool) {
	switch v := value.(type) {
	case string:
		v = strings.TrimSpace(v)
		if v != "" && len(v) <= 200 {
			return v, true
		}
	case float64:
		if v >= 0 {
			return v, true
		}
	}

	return nil, false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	return keys
}

var embeddedIdentifier = regexp.MustCompile(`(?i)["']?\b(deployment[_-]?(?:uuid|id)|job[_-]?(?:uuid|id)|task[_-]?(?:uuid|id)|operation[_-]?(?:uuid|id)|execution[_-]?(?:uuid|id)|build[_-]?(?:uuid|id))\b["']?\s*[:=]\s*["']?([a-zA-Z0-9_-]+)`)

func decodedValues(text string) []any {
	text = strings.TrimSpace(text)
	var decoded any
	if json.Unmarshal([]byte(text), &decoded) == nil {
		return []any{decoded}
	}
	start := strings.IndexAny(text, "{[")
	end := strings.LastIndexAny(text, "}]")
	if start >= 0 && end > start && json.Unmarshal([]byte(text[start:end+1]), &decoded) == nil {
		return []any{decoded}
	}

	return nil
}

func resultValues(result any) ([]any, string) {
	data, err := json.Marshal(result)
	if err != nil {
		return nil, ""
	}
	var envelope struct {
		Output     string         `json:"output"`
		Structured jsontext.Value `json:"structured"`
	}
	_ = json.Unmarshal(data, &envelope)
	var values []any
	if len(envelope.Structured) > 0 && string(envelope.Structured) != "null" {
		var structured any
		if json.Unmarshal(envelope.Structured, &structured) == nil {
			values = append(values, structured)
		}
	}
	values = append(values, decodedValues(envelope.Output)...)

	return values, envelope.Output
}

func nestedJSON(text string) (any, bool) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "{") && !strings.HasPrefix(text, "[") {
		return nil, false
	}
	var value any
	if json.Unmarshal([]byte(text), &value) != nil {
		return nil, false
	}

	return value, true
}

func extractOperations(values []any, text string) []trackedOperation {
	var operations []trackedOperation
	add := func(kind string, value any) {
		id, ok := identifier(value)
		if !ok || kind == "" || len(operations) >= 10 {
			return
		}
		for _, existing := range operations {
			if existing.Kind == kind && fmt.Sprint(existing.ID) == fmt.Sprint(id) {
				return
			}
		}
		operations = append(operations, trackedOperation{Kind: kind, ID: id})
	}

	var walk func(value any, parent string, depth int)
	walk = func(value any, parent string, depth int) {
		if depth > 8 {
			return
		}
		switch v := value.(type) {
		case map[string]any:
			parentKey := normalizeKey(parent)
			for _, kind := range operationKinds {
				if parentKey == kind || parentKey == kind+"s" {
					if id, ok := v["uuid"]; ok {
						add(kind, id)
					} else if id, ok := v["id"]; ok {
						add(kind, id)
					}
				}
			}
			for _, key := range sortedKeys(v) {
				if kind := operationKind(key); kind != "" {
					add(kind, v[key])
				}
				walk(v[key], key, depth+1)
			}
		case []any:
			for _, item := range v {
				walk(item, parent, depth+1)
			}
		case string:
			if nested, ok := nestedJSON(v); ok {
				walk(nested, parent, depth+1)
			}
		}
	}
	for _, value := range values {
		walk(value, "", 0)
	}
	if len(operations) == 0 {
		for _, match := range embeddedIdentifier.FindAllStringSubmatch(text, 10) {
			add(operationKind(match[1]), match[2])
		}
	}

	return operations
}

type statusSchema struct {
	Properties map[string]struct {
		Type any `json:"type"`
	} `json:"properties"`
	Required []string `json:"required"`
}

func findStatusCheck(tools []mcpclient.Tool, operation trackedOperation, writeTool string, original map[string]any) (operationCheck, bool) {
	bestScore := 0
	var best operationCheck

	for _, tool := range tools {
		if tool.Name == writeTool || mcpclient.ClassifyTool(tool) != mcpclient.AccessRead {
			continue
		}
		words := wordsOf(tool.Name)
		if hasWord(words, "logs", "log", "list", "ls", "search", "history") {
			continue
		}
		explicitRead := tool.Annotations != nil && tool.Annotations.ReadOnlyHint != nil && *tool.Annotations.ReadOnlyHint
		reads := hasWord(words, "get", "show", "check", "fetch", "read", "status", "describe", "inspect", "state", "view")
		if !reads && !explicitRead {
			continue
		}
		related := hasWord(words, operation.Kind, operation.Kind+"s") || (operation.Kind == "deployment" && hasWord(words, "deploy"))
		status := hasWord(words, "status", "state")
		if !related && !status {
			continue
		}

		var schema statusSchema
		if json.Unmarshal(tool.InputSchema, &schema) != nil || len(schema.Properties) == 0 {
			continue
		}

		parameter := ""
		parameterScore := 0
		for _, key := range sortedKeys(schema.Properties) {
			score := 0
			switch {
			case operationKind(key) == operation.Kind:
				score = 30
			case related && slices.Contains([]string{"uuid", "id", "identifier"}, normalizeKey(key)):
				score = 20
			case status && slices.Contains([]string{"uuid", "id"}, normalizeKey(key)):
				score = 10
			}
			if score > parameterScore {
				parameter, parameterScore = key, score
			}
		}
		if parameter == "" {
			continue
		}

		args := map[string]any{parameter: operation.ID}
		property := schema.Properties[parameter]
		if property.Type == "string" {
			args[parameter] = fmt.Sprint(operation.ID)
		} else if property.Type == "integer" || property.Type == "number" {
			if text, ok := operation.ID.(string); ok {
				n, err := strconv.ParseInt(text, 10, 64)
				if err != nil {
					continue
				}
				args[parameter] = n
			}
		}
		possible := true
		for _, required := range schema.Required {
			if _, ok := args[required]; ok {
				continue
			}
			if value, ok := original[required]; ok {
				args[required] = value
			} else {
				possible = false
			}
		}
		if !possible {
			continue
		}

		score := parameterScore
		if related {
			score += 40
		}
		if status {
			score += 15
		}
		if explicitRead {
			score += 5
		}
		if score > bestScore {
			bestScore = score
			best = operationCheck{Operation: operation, Tool: tool.Name, Arguments: args}
		}
	}

	return best, bestScore > 0
}

var plainStatus = regexp.MustCompile(`(?im)^\s*(?:status|state|deployment status)\s*[:=]\s*["']?([a-zA-Z_-]+)`)

// statusOf reads status fields without interpreting deployment logs.
func statusOf(values []any, text string, id any) (string, string) {
	var found, reason string
	matched := false

	var walk func(value any, depth int)
	walk = func(value any, depth int) {
		if depth > 8 || matched {
			return
		}
		switch v := value.(type) {
		case map[string]any:
			status := ""
			for _, key := range []string{"status", "state", "deployment_status", "job_status", "task_status"} {
				if value, ok := v[key].(string); ok {
					status = value
					break
				}
			}
			if status != "" {
				hasID, same := false, false
				if id != nil {
					for _, key := range []string{"deployment_uuid", "deployment_id", "deploymentUuid", "deploymentId", "job_uuid", "job_id", "jobUuid", "jobId", "task_uuid", "task_id", "operation_uuid", "operation_id", "uuid"} {
						if value, ok := v[key]; ok {
							hasID = true
							if fmt.Sprint(value) == fmt.Sprint(id) {
								same = true
							}
						}
					}
				}
				if !hasID || same {
					matched = true
					found = terminalStatus(status)
					for _, key := range []string{"error", "error_message", "failure_reason", "reason", "message"} {
						if value, ok := v[key].(string); ok && strings.TrimSpace(value) != "" {
							reason = value
							break
						}
					}
					if reason == "" && found == "failed" {
						reason = status
					}

					return
				}
			}
			for _, key := range sortedKeys(v) {
				if slices.Contains([]string{"logs", "log", "application", "server", "resource"}, key) {
					continue
				}
				walk(v[key], depth+1)
			}
		case []any:
			for _, item := range v {
				walk(item, depth+1)
			}
		case string:
			if nested, ok := nestedJSON(v); ok {
				walk(nested, depth+1)
			}
		}
	}
	for _, value := range values {
		walk(value, 0)
	}
	if matched {
		return found, reason
	}
	if len(values) == 0 {
		if match := plainStatus.FindStringSubmatch(text); len(match) > 1 {
			return terminalStatus(match[1]), match[1]
		}
		if state := terminalStatus(text); state != "running" {
			return state, strings.TrimSpace(text)
		}
	}

	return "", ""
}

func terminalStatus(status string) string {
	switch strings.ReplaceAll(strings.ToLower(strings.TrimSpace(status)), "_", "-") {
	case "finished", "completed", "complete", "success", "successful", "succeeded", "done", "ok", "deployed":
		return "success"
	case "failed", "failure", "error", "errored", "cancelled", "canceled", "cancelled-by-user", "canceled-by-user", "aborted", "timed-out", "timeout":
		return "failed"
	default:
		return "running"
	}
}

func truncateText(text string, limit int) string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}

	return text
}

var arabizi = regexp.MustCompile(`[a-z][23579]|[23579][a-z]`)

func messageLanguage(history []ai.ConversationMessage) string {
	dictionaries := []struct {
		language string
		weight   int
		words    []string
	}{
		{"ary", 3, strings.Fields("wach chno chnou chhal t9der t9dr liya lia dir der dyal dial dyali bghit bghiti 3afak afak fin fih kayn kayna daba salam labas kifach 3lach had hada hadak hadi ghadi khasni m3a m3ak wla wela checki chouf chuf sift sifet nta ana kaykhdm hadchi")},
		{"fr", 1, strings.Fields("le la les une un des du je tu vous peux pouvez est ce cette pour avec sur déploie déployer redéploie relance mon ma mes bonjour merci")},
		{"en", 1, strings.Fields("the a an can could please you is are my this to on with what show deploy redeploy restart hello hi check it")},
	}

	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role != ai.RoleUser {
			continue
		}
		text := strings.TrimSpace(storedMessage(history[i]).Text())
		normalized := strings.TrimRight(strings.ToLower(text), ".!?,")
		if slices.Contains([]string{"yes", "y", "confirm", "confirm it", "yes confirm", "ah", "oui", "ok", "wakha", "no", "n", "cancel", "la", "non"}, normalized) {
			continue
		}
		for _, r := range text {
			if unicode.In(r, unicode.Arabic) {
				return "ar"
			}
		}
		scores := map[string]int{}
		for _, word := range wordsOf(text) {
			for _, dictionary := range dictionaries {
				if slices.Contains(dictionary.words, word) {
					scores[dictionary.language] += dictionary.weight
				}
			}
			if len(word) < 9 && arabizi.MatchString(word) {
				scores["ary"] += 2
			}
		}
		best := ""
		bestScore := 0
		for _, language := range []string{"ary", "en", "fr"} {
			if scores[language] > bestScore {
				best, bestScore = language, scores[language]
			}
		}
		if best != "" {
			return best
		}
	}

	return "ary"
}

func resourceName(history []ai.ConversationMessage, arguments map[string]any) string {
	for _, key := range []string{"name", "app", "application", "app_name", "application_name", "resource_name", "service_name"} {
		if value, ok := arguments[key].(string); ok && strings.TrimSpace(value) != "" {
			return truncateText(value, 100)
		}
	}
	ids := map[string]bool{}
	for _, value := range arguments {
		if text, ok := value.(string); ok && text != "" {
			ids[text] = true
		}
	}
	name := ""
	var walk func(value any, depth int)
	walk = func(value any, depth int) {
		if depth > 10 {
			return
		}
		switch v := value.(type) {
		case map[string]any:
			for _, key := range []string{"uuid", "id", "resource_uuid", "application_uuid"} {
				if id, ok := v[key].(string); ok && ids[id] {
					for _, label := range []string{"name", "application_name", "resource_name", "title"} {
						if candidate, ok := v[label].(string); ok && strings.TrimSpace(candidate) != "" {
							name = truncateText(candidate, 100)
						}
					}
				}
			}
			for _, key := range sortedKeys(v) {
				walk(v[key], depth+1)
			}
		case []any:
			for _, item := range v {
				walk(item, depth+1)
			}
		case string:
			if nested, ok := nestedJSON(v); ok {
				walk(nested, depth+1)
			}
		}
	}
	for _, row := range history {
		for _, result := range storedMessage(row).ToolResults() {
			var output any
			if json.Unmarshal(result.Output, &output) == nil {
				walk(output, 0)
			}
		}
	}
	if name != "" {
		return name
	}

	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role != ai.RoleUser {
			continue
		}
		text := strings.ReplaceAll(storedMessage(history[i]).Text(), "l'", "l ")
		words := wordsOf(text)
		for j := 0; j+1 < len(words); j++ {
			if slices.Contains([]string{"deploy", "redeploy", "déploie", "déployer", "deployi", "redeployi", "restart", "restarti", "deploie"}, words[j]) {
				k := j + 1
				for k < len(words) && slices.Contains([]string{"l", "the", "le", "la", "app", "application", "dyal"}, words[k]) {
					k++
				}
				if k < len(words) && !ids[words[k]] {
					return truncateText(words[k], 100)
				}
			}
		}
	}

	return ""
}
