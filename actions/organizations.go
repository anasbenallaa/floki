package actions

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// OrganizationImages are the changes to an organization's images. Without a new file, an image stays unless it's removed.
type OrganizationImages struct {
	Logo            *web.Upload `json:"logo"`
	RemoveLogo      bool        `json:"remove_logo"`
	Signature       *web.Upload `json:"signature"`
	RemoveSignature bool        `json:"remove_signature"`
	Stamp           *web.Upload `json:"stamp"`
	RemoveStamp     bool        `json:"remove_stamp"`
}

func (f *OrganizationImages) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Logo, rule.Image, rule.Max(2048)),
		rule.Field(&f.Signature, rule.Mimes("png"), rule.Max(2048)),
		rule.Field(&f.Stamp, rule.Image, rule.Max(2048)),
	)
}

// FindOrganization returns the user's organization of a type, and starts an empty one the first time.
func FindOrganization(ctx context.Context, kind models.OrganizationType) (models.Organization, error) {
	organization, _, err := model.FirstOrCreate[models.Organization](ctx, db.Values{
		"user_id": models.CurrentUser(ctx).ID,
		"type":    kind,
	}, nil)

	return organization, err
}

func UpdateOrganization(ctx context.Context, organization *models.Organization, images OrganizationImages, values db.Values) error {
	var replaced []string

	replace := func(column string, current *string, upload *web.Upload, remove bool) error {
		if upload == nil && !remove {
			return nil
		}

		values[column] = nil

		if upload != nil {
			path, err := upload.Store(ctx, storage.From(ctx), organization.Directory())
			if err != nil {
				return err
			}

			values[column] = path
		}

		if current != nil {
			replaced = append(replaced, *current)
		}

		return nil
	}

	if err := replace("logo_path", organization.LogoPath, images.Logo, images.RemoveLogo); err != nil {
		return err
	}

	if err := replace("signature_path", organization.SignaturePath, images.Signature, images.RemoveSignature); err != nil {
		return err
	}

	if err := replace("stamp_path", organization.StampPath, images.Stamp, images.RemoveStamp); err != nil {
		return err
	}

	if err := model.Update(ctx, organization, values); err != nil {
		return err
	}

	// The images have changed by now, so a leftover file isn't worth failing for...
	for _, path := range replaced {
		if err := storage.Delete(ctx, path); err != nil {
			laravel.Report(ctx, err)
		}
	}

	return nil
}
