// Package search finds records of any kind by the attributes that they say they have.
package search

import (
	"context"
	"strings"
)

// Searchable is a record that says what it can be found by.
type Searchable interface {
	SearchEntries() []Entry
}

// Entry is found by its label, its detail and its keywords, and only the keywords aren't shown.
type Entry struct {
	Label    string   `json:"label"`
	Detail   string   `json:"detail"`
	Keywords []string `json:"keywords,omitempty"`
	URL      string   `json:"url"`
	// IsFile is whether the URL has a file instead of a page.
	IsFile bool `json:"isFile"`
}

type Group struct {
	Heading string  `json:"heading"`
	Entries []Entry `json:"entries"`
}

// Source finds the entries of one group that have every word of a text.
type Source func(ctx context.Context, text string) (Group, error)

// limit is enough to show every detail of an organization.
const limit = 20

// In searches the records that load returns, which must be only those that the user may see.
func In[T Searchable](heading string, load func(context.Context) ([]T, error)) Source {
	return func(ctx context.Context, text string) (Group, error) {
		group := Group{Heading: heading, Entries: []Entry{}}

		records, err := load(ctx)
		if err != nil {
			return group, err
		}

		words := strings.Fields(strings.ToLower(text))
		for _, record := range records {
			for _, entry := range record.SearchEntries() {
				if len(group.Entries) < limit && entry.has(words, heading) {
					group.Entries = append(group.Entries, entry)
				}
			}
		}

		return group, nil
	}
}

func (e Entry) has(words []string, heading string) bool {
	texts := append([]string{heading, e.Label, e.Detail}, e.Keywords...)
	all := strings.ToLower(strings.Join(texts, "\n"))

	for _, word := range words {
		if !strings.Contains(all, word) {
			return false
		}
	}

	return true
}
