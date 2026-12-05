package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

// InvoiceOrganization has what invoices can show about an organization, and the designs that they can have.
type InvoiceOrganization struct {
	Type          models.OrganizationType     `json:"type"`
	Label         string                      `json:"label"`
	LogoPath      *string                     `json:"logo_path"`
	SignaturePath *string                     `json:"signature_path"`
	StampPath     *string                     `json:"stamp_path"`
	Details       []models.OrganizationDetail `json:"details"`
	Designs       []models.InvoiceDesign      `json:"designs"`
}

func DescribeForInvoices(ctx context.Context, organization *models.Organization) (InvoiceOrganization, error) {
	designs, err := model.Related[models.InvoiceDesign](organization, "invoice_designs").
		OrderByDesc("is_default").OrderBy("id").
		Get(ctx)

	return InvoiceOrganization{
		Type:          organization.Type,
		Label:         organization.Type.Label(),
		LogoPath:      organization.LogoPath,
		SignaturePath: organization.SignaturePath,
		StampPath:     organization.StampPath,
		Details:       organization.Details(),
		Designs:       designs,
	}, err
}

// MakeInvoiceDesignDefault makes the design the only default one of its organization.
func MakeInvoiceDesignDefault(ctx context.Context, design *models.InvoiceDesign) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Query[models.InvoiceDesign]().
			WhereEq("organization_id", design.OrganizationID).
			WhereEq("is_default", true).
			Update(ctx, db.Values{"is_default": false})
		if err != nil {
			return err
		}

		return model.Update(ctx, design, db.Values{"is_default": true})
	})
}

// DeleteInvoiceDesign passes the default on to the oldest design that's left.
func DeleteInvoiceDesign(ctx context.Context, design *models.InvoiceDesign) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, design); err != nil || !design.IsDefault {
			return err
		}

		oldest, err := model.Query[models.InvoiceDesign]().
			WhereEq("organization_id", design.OrganizationID).
			OrderBy("id").Limit(1).
			Get(ctx)
		if err != nil || len(oldest) == 0 {
			return err
		}

		return model.Update(ctx, &oldest[0], db.Values{"is_default": true})
	})
}

// DeleteUnusedInvoiceImages deletes the images that none of the organization's designs has anymore.
// It isn't done while a design is edited, as undoing a change can bring its image back.
func DeleteUnusedInvoiceImages(ctx context.Context, organization *models.Organization) error {
	designs, err := model.Related[models.InvoiceDesign](organization, "invoice_designs").Get(ctx)
	if err != nil {
		return err
	}

	used := map[any]bool{}
	for _, design := range designs {
		used[design.Layout.V.Settings["image"]] = true
	}

	for image, err := range storage.Files(ctx, organization.InvoiceDirectory()) {
		if err != nil {
			return err
		}
		if used[image] {
			continue
		}
		if err := storage.Delete(ctx, image); err != nil {
			return err
		}
	}

	return nil
}
