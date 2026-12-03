package tests

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json/v2"
	"testing"

	"github.com/fxamacker/cbor/v2"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
)

// Authenticator stands in for a browser and its password manager, and holds one passkey.
type Authenticator struct {
	Origin    string
	Flags     protocol.AuthenticatorFlags
	SignCount uint32

	t          testing.TB
	key        *ecdsa.PrivateKey
	id         []byte
	userHandle []byte
}

func NewAuthenticator(t testing.TB, client *laraveltest.Client) *Authenticator {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	return &Authenticator{
		Origin: config.From(client.Context()).App.URL,
		Flags:  protocol.FlagUserPresent | protocol.FlagUserVerified,
		t:      t,
		key:    key,
		id:     []byte(rand.Text()),
	}
}

// Register makes a passkey from the options and returns what the browser would submit.
func (a *Authenticator) Register(options protocol.PublicKeyCredentialCreationOptions) string {
	a.t.Helper()

	// The options came back through JSON, so the ID is the text that the browser decodes.
	userHandle, err := base64.RawURLEncoding.DecodeString(options.User.ID.(string))
	if err != nil {
		a.t.Fatal(err)
	}
	a.userHandle = userHandle

	point, err := a.key.PublicKey.Bytes()
	if err != nil {
		a.t.Fatal(err)
	}

	data := a.data(options.RelyingParty.ID, protocol.FlagAttestedCredentialData)
	data = append(data, make([]byte, 16)...)
	data = binary.BigEndian.AppendUint16(data, uint16(len(a.id)))
	data = append(data, a.id...)
	data = append(data, a.cbor(map[int]any{
		1:  int(webauthncose.EllipticKey),
		3:  int(webauthncose.AlgES256),
		-1: int(webauthncose.P256),
		-2: point[1:33],
		-3: point[33:],
	})...)

	return a.credential(map[string]any{
		"clientDataJSON":    a.clientData(protocol.CreateCeremony, options.Challenge),
		"attestationObject": encode(a.cbor(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": data})),
	})
}

// LogIn signs the options' challenge and returns what the browser would submit.
func (a *Authenticator) LogIn(options protocol.PublicKeyCredentialRequestOptions) string {
	a.t.Helper()

	a.SignCount++
	data := a.data(options.RelyingPartyID, 0)
	clientData := a.clientData(protocol.AssertCeremony, options.Challenge)

	decoded, err := base64.RawURLEncoding.DecodeString(clientData)
	if err != nil {
		a.t.Fatal(err)
	}

	clientHash := sha256.Sum256(decoded)
	signed := sha256.Sum256(append(bytes.Clone(data), clientHash[:]...))

	signature, err := ecdsa.SignASN1(rand.Reader, a.key, signed[:])
	if err != nil {
		a.t.Fatal(err)
	}

	return a.credential(map[string]any{
		"clientDataJSON":    clientData,
		"authenticatorData": encode(data),
		"signature":         encode(signature),
		"userHandle":        encode(a.userHandle),
	})
}

// Impersonate claims another authenticator's passkey while signing with its own key.
func (a *Authenticator) Impersonate(other *Authenticator) {
	a.id, a.userHandle = other.id, other.userHandle
}

func (a *Authenticator) data(relyingPartyID string, flags protocol.AuthenticatorFlags) []byte {
	hash := sha256.Sum256([]byte(relyingPartyID))

	return binary.BigEndian.AppendUint32(append(hash[:], byte(a.Flags|flags)), a.SignCount)
}

func (a *Authenticator) clientData(ceremony protocol.CeremonyType, challenge protocol.URLEncodedBase64) string {
	return encode(a.json(map[string]any{
		"type":        ceremony,
		"challenge":   challenge.String(),
		"origin":      a.Origin,
		"crossOrigin": false,
	}))
}

func (a *Authenticator) credential(response map[string]any) string {
	return string(a.json(map[string]any{
		"id":                     encode(a.id),
		"rawId":                  encode(a.id),
		"type":                   "public-key",
		"clientExtensionResults": map[string]any{},
		"response":               response,
	}))
}

func (a *Authenticator) json(value any) []byte {
	encoded, err := json.Marshal(value)
	if err != nil {
		a.t.Fatal(err)
	}

	return encoded
}

func (a *Authenticator) cbor(value any) []byte {
	encoded, err := cbor.Marshal(value)
	if err != nil {
		a.t.Fatal(err)
	}

	return encoded
}

func encode(value []byte) string {
	return base64.RawURLEncoding.EncodeToString(value)
}
