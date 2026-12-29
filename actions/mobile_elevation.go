package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// MobileElevation is how long a device keeps access to the vault and the buckets after its user confirmed the
// password. Using it doesn't extend it.
const MobileElevation = 15 * time.Minute

const (
	MobileElevated        = "elevated"
	MobileElevationFailed = "elevation_failed"
	MobileElevationEnded  = "elevation_ended"
	MobileSecretRevealed  = "secret_revealed"
	MobileKeyCreated      = "key_created"
	MobilePasswordChanged = "password_changed"
)

func IsMobileElevated(ctx context.Context, device *models.MobileDevice) bool {
	return device.ElevatedUntil != nil && date.Now(ctx).Before(*device.ElevatedUntil)
}

func ElevateMobileDevice(ctx context.Context, device *models.MobileDevice, ip string) error {
	until := date.Now(ctx).Add(MobileElevation)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, device, db.Values{"elevated_until": until}); err != nil {
			return err
		}
		device.ElevatedUntil = &until

		return AuditMobile(ctx, &device.UserID, MobileElevated, device.Name, ip)
	})
}

func EndMobileElevation(ctx context.Context, device *models.MobileDevice, ip string) error {
	if !IsMobileElevated(ctx, device) {
		return nil
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, device, db.Values{"elevated_until": nil}); err != nil {
			return err
		}
		device.ElevatedUntil = nil

		return AuditMobile(ctx, &device.UserID, MobileElevationEnded, device.Name, ip)
	})
}

// AuditMobileDevice records something sensitive that a device did. What names the record, never its contents.
func AuditMobileDevice(ctx context.Context, device *models.MobileDevice, event, what, ip string) error {
	label := device.Name
	if what != "" {
		label += " · " + what
	}

	return AuditMobile(ctx, &device.UserID, event, label, ip)
}
