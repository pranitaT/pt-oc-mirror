//nolint:wrapcheck // we do not care about wrapping errors in tests
package testutils

import (
	"bytes"
	"crypto"
	"encoding/json"

	// golang.org/x/crypto/openpgp is deprecated, but it is what oc-mirror verifies release signatures with.
	"golang.org/x/crypto/openpgp"        //nolint:staticcheck
	"golang.org/x/crypto/openpgp/armor"  //nolint:staticcheck
	"golang.org/x/crypto/openpgp/packet" //nolint:staticcheck

	"github.com/openshift/oc-mirror/v2/internal/pkg/api/v2alpha1"
)

// ReleaseSigner signs release image digests with an ephemeral, test-only PGP key, producing
// signatures in the format oc-mirror verifies. The matching public key must be handed to
// oc-mirror through OCP_SIGNATURE_VERIFICATION_PK.
type ReleaseSigner struct {
	entity *openpgp.Entity
	config *packet.Config
}

// NewReleaseSigner generates a new throwaway PGP key.
func NewReleaseSigner() (*ReleaseSigner, error) {
	config := &packet.Config{DefaultHash: crypto.SHA256}
	entity, err := openpgp.NewEntity("oc-mirror test release signer", "", "test@example.com", config)
	if err != nil {
		return nil, err
	}
	return &ReleaseSigner{entity: entity, config: config}, nil
}

// PublicKey returns the armored public key that verifies the signatures of this signer.
func (s *ReleaseSigner) PublicKey() ([]byte, error) {
	var buf bytes.Buffer
	w, err := armor.Encode(&buf, openpgp.PublicKeyType, nil)
	if err != nil {
		return nil, err
	}
	if err := s.entity.Serialize(w); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Sign returns a signed "atomic container signature" attesting that dockerReference has the
// manifest digest digest (in the form "sha256:<hex>").
func (s *ReleaseSigner) Sign(dockerReference, digest string) ([]byte, error) {
	var content v2alpha1.SignatureContentSchema
	content.Critical.Type = "atomic container signature"
	content.Critical.Identity.DockerReference = dockerReference
	content.Critical.Image.DockerManifestDigest = digest
	payload, err := json.Marshal(content)
	if err != nil {
		return nil, err
	}

	var signed bytes.Buffer
	w, err := openpgp.Sign(&signed, s.entity, nil, s.config)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(payload); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return signed.Bytes(), nil
}
