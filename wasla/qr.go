package wasla

import (
	"encoding/base64"

	qrcode "github.com/skip2/go-qrcode"
)

// QRImage draws the text of a QR code as a PNG data URL, for when Wasla only sends the text.
func QRImage(text string) string {
	png, err := qrcode.Encode(text, qrcode.Medium, 320)
	if err != nil {
		return ""
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}
