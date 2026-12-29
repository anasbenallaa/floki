package mcpservers

import (
	"fmt"

	mcp "github.com/reusserdesign/laravel-go-mcp"
	"go.laravel.com/model"

	"app/handlers/buckets"
	"app/handlers/vaultunlocks"
	"app/models"
)

const bucketsLocked = "The buckets are locked. Unlock them in the chat with your password or passkey, then ask again."

// bucketsAccess says why the buckets can't be read now, or nothing when they can. Only the chat inside Floki has the
// browser session that the vault unlock lives in, so a call over /mcp with a key is always refused.
func bucketsAccess(r *mcp.Request) (map[string]any, bool) {
	request := chatRequest(r)
	if request == nil {
		return map[string]any{"locked": true, "error": "The buckets aren't available over /mcp, because they need the " +
			"user to unlock them with a password or passkey in Floki."}, false
	}
	if !vaultunlocks.IsUnlocked(request) {
		hasPasskey, _ := model.Related[models.Passkey](models.CurrentUser(r), "passkeys").Exists(r)

		return map[string]any{"locked": true, "unlock": "buckets", "has_passkey": hasPasskey, "error": bucketsLocked}, false
	}

	return nil, true
}

type ListBuckets struct{ readOnly }

func (ListBuckets) Description() string {
	return "Lists the storage buckets, grouped by storage key or Cloudflare account. The buckets are locked until the " +
		"user unlocks them in the chat with a password or passkey."
}

func (ListBuckets) Schema() mcp.Schema { return object(map[string]any{}) }

func (ListBuckets) Handle(r *mcp.Request) (*mcp.Response, error) {
	if refused, ok := bucketsAccess(r); !ok {
		return mcp.Structured(refused), nil
	}
	listed, err := buckets.ListBuckets(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}

	return mcp.Structured(map[string]any{"storage": listed}), nil
}

func bucketArguments(r *mcp.Request) (buckets.Storage, string, map[string]any, error) {
	ref := r.String("storage")
	name := r.String("bucket")
	storage, bucket, err := buckets.Open(r, ref, name)
	if err != nil {
		return storage, "", map[string]any{"error": fmt.Sprintf("There's no bucket %q in the storage %q.", name, ref)}, nil
	}

	return storage, bucket, nil, nil
}

type ListBucketFiles struct{ readOnly }

func (ListBucketFiles) Description() string {
	return "Lists the folders and files of a bucket, or of a folder in it. The buckets are locked until the user " +
		"unlocks them in the chat with a password or passkey."
}

func (ListBucketFiles) Schema() mcp.Schema {
	return object(map[string]any{
		"storage": text("The storage ref, from list-buckets."),
		"bucket":  text("The bucket name, from list-buckets."),
		"folder":  text("A folder in the bucket. The top without it."),
	}, "storage", "bucket")
}

func (ListBucketFiles) Handle(r *mcp.Request) (*mcp.Response, error) {
	if refused, ok := bucketsAccess(r); !ok {
		return mcp.Structured(refused), nil
	}
	storage, bucket, problem, err := bucketArguments(r)
	if err != nil || problem != nil {
		return mcp.Structured(problem), err
	}
	folder := buckets.Clean(r.String("folder"))
	listing, err := storage.Client.List(r, bucket, folder, "", 200)
	if problem, ok := buckets.Problem(err); ok {
		return mcp.Structured(map[string]any{"bucket": bucket, "folder": folder, "problem": problem}), nil
	}
	if err != nil {
		return nil, err
	}

	return mcp.Structured(map[string]any{"storage": storage.Ref, "bucket": bucket, "folder": folder,
		"entries": listing.Entries, "more": listing.Next != ""}), nil
}

type GetBucketMetrics struct{ readOnly }

func (GetBucketMetrics) Description() string {
	return "Gets the metrics that the bucket page shows: storage, objects, operations and errors over a day, week or " +
		"month. The buckets are locked until the user unlocks them in the chat with a password or passkey."
}

func (GetBucketMetrics) Schema() mcp.Schema {
	return object(map[string]any{
		"storage": text("The storage ref, from list-buckets."),
		"bucket":  text("The bucket name, from list-buckets."),
		"period":  text("day, week or month. Month by default.", "day", "week", "month"),
	}, "storage", "bucket")
}

func (GetBucketMetrics) Handle(r *mcp.Request) (*mcp.Response, error) {
	if refused, ok := bucketsAccess(r); !ok {
		return mcp.Structured(refused), nil
	}
	storage, bucket, problem, err := bucketArguments(r)
	if err != nil || problem != nil {
		return mcp.Structured(problem), err
	}
	if !storage.HasMetrics {
		return mcp.Structured(map[string]any{"bucket": bucket, "metrics": nil,
			"note": "This storage has no metrics. Only Cloudflare buckets have them."}), nil
	}
	metrics, err := buckets.ReadMetrics(r, storage, bucket, r.String("period"))
	if err != nil {
		return nil, err
	}

	return mcp.Structured(map[string]any{"storage": storage.Ref, "bucket": bucket, "metrics": metrics}), nil
}

type ListVaultEntries struct{ readOnly }

func (ListVaultEntries) Description() string {
	return "Lists the vault entries by their names only: websites and usernames of logins, and names of storage keys, " +
		"email accounts and Cloudflare tokens. It never gives passwords, keys or notes. The vault is locked until the " +
		"user unlocks it in the chat with a password or passkey."
}

func (ListVaultEntries) Schema() mcp.Schema { return object(map[string]any{}) }

func (ListVaultEntries) Handle(r *mcp.Request) (*mcp.Response, error) {
	if refused, ok := bucketsAccess(r); !ok {
		return mcp.Structured(refused), nil
	}
	user := models.CurrentUser(r)

	logins, err := model.Related[models.Login](user, "logins").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	listedLogins := []map[string]any{}
	for _, l := range logins {
		listedLogins = append(listedLogins, map[string]any{"id": l.ID, "websites": l.Websites.V, "username": l.Username})
	}

	keys, err := model.Related[models.StorageKey](user, "storage_keys").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	listedKeys := []map[string]any{}
	for _, k := range keys {
		listedKeys = append(listedKeys, map[string]any{"id": k.ID, "name": k.Name, "tag": k.Tag, "bucket": k.Bucket})
	}

	return mcp.Structured(map[string]any{"logins": listedLogins, "storage_keys": listedKeys}), nil
}
