package authentication

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"sync"
	"time"

	"github.com/bytemare/opaque"
	"github.com/bytemare/opaque/message"
)

var ErrOPAQUE = errors.New("invalid password exchange")

const opaqueExchangeTTL = 2 * time.Minute

type OpaqueExchange struct {
	configuration *opaque.Configuration
	server        *opaque.Server
	mu            sync.Mutex
	pending       map[string]opaquePending
}

type opaquePending struct {
	credentialID string
	clientMAC    []byte
	expires      time.Time
}

type OpaqueCredential struct {
	ID, ClientIdentity string
	RegistrationRecord []byte
}

func NewOpaqueExchange(setup string) (*OpaqueExchange, error) {
	if setup == "" || len(setup) > 4096 {
		return nil, ErrOPAQUE
	}
	configuration := opaque.DefaultConfiguration()
	material, err := configuration.DecodeServerKeyMaterialHex(setup)
	if err != nil {
		return nil, ErrOPAQUE
	}
	server, err := configuration.Server()
	if err != nil {
		return nil, ErrOPAQUE
	}
	if err := server.SetKeyMaterial(material); err != nil {
		material.Flush()
		return nil, ErrOPAQUE
	}
	return &OpaqueExchange{configuration: configuration, server: server, pending: make(map[string]opaquePending)}, nil
}

// GenerateOpaqueSetup creates the long-lived server setup value. Operators
// must store it as a deployment secret and keep it stable across restarts.
func GenerateOpaqueSetup() (string, error) {
	configuration := opaque.DefaultConfiguration()
	private, public := configuration.KeyGen()
	material := &opaque.ServerKeyMaterial{
		Identity: []byte("sealr"), PrivateKey: private,
		PublicKeyBytes: public.Encode(), OPRFGlobalSeed: configuration.GenerateOPRFSeed(),
	}
	defer material.Flush()
	return material.Hex(), nil
}

func (x *OpaqueExchange) RegistrationResponse(credentialID string, request []byte) ([]byte, error) {
	if credentialID == "" || len(credentialID) > 128 || len(request) == 0 || len(request) > 4096 {
		return nil, ErrOPAQUE
	}
	deserializer, err := x.configuration.Deserializer()
	if err != nil {
		return nil, ErrOPAQUE
	}
	message, err := deserializer.RegistrationRequest(request)
	if err != nil {
		return nil, ErrOPAQUE
	}
	response, err := x.server.RegistrationResponse(message, []byte(credentialID), nil)
	if err != nil {
		return nil, ErrOPAQUE
	}
	return response.Serialize(), nil
}

func (x *OpaqueExchange) ValidateRegistrationRecord(encoded []byte) ([]byte, error) {
	if len(encoded) == 0 || len(encoded) > 4096 {
		return nil, ErrOPAQUE
	}
	deserializer, err := x.configuration.Deserializer()
	if err != nil {
		return nil, ErrOPAQUE
	}
	record, err := deserializer.RegistrationRecord(encoded)
	if err != nil {
		return nil, ErrOPAQUE
	}
	return record.Serialize(), nil
}

func (x *OpaqueExchange) LoginStart(credential OpaqueCredential, request []byte) (string, []byte, error) {
	if credential.ClientIdentity == "" || len(request) == 0 || len(request) > 4096 {
		return "", nil, ErrOPAQUE
	}
	deserializer, err := x.configuration.Deserializer()
	if err != nil {
		return "", nil, ErrOPAQUE
	}
	ke1, err := deserializer.KE1(request)
	if err != nil {
		return "", nil, ErrOPAQUE
	}
	credentialID := credential.ID
	var clientRecord *opaque.ClientRecord
	if credentialID == "" || len(credential.RegistrationRecord) == 0 {
		credentialID = ""
		clientRecord, err = x.configuration.GetFakeRecord([]byte(credential.ClientIdentity))
	} else {
		var registration *message.RegistrationRecord
		registration, err = deserializer.RegistrationRecord(credential.RegistrationRecord)
		if err == nil {
			clientRecord = &opaque.ClientRecord{
				RegistrationRecord:   registration,
				CredentialIdentifier: []byte(credential.ID),
				ClientIdentity:       []byte(credential.ClientIdentity),
			}
		}
	}
	if err != nil || clientRecord == nil {
		return "", nil, ErrOPAQUE
	}
	ke2, output, err := x.server.GenerateKE2(ke1, clientRecord)
	if err != nil {
		return "", nil, ErrOPAQUE
	}
	var tokenBytes [32]byte
	if _, err := rand.Read(tokenBytes[:]); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes[:])
	x.mu.Lock()
	x.expireLocked(time.Now())
	x.pending[token] = opaquePending{credentialID: credentialID, clientMAC: append([]byte(nil), output.ClientMAC...), expires: time.Now().Add(opaqueExchangeTTL)}
	x.mu.Unlock()
	return token, ke2.Serialize(), nil
}

func (x *OpaqueExchange) LoginFinish(token string, request []byte) (string, error) {
	if token == "" || len(request) == 0 || len(request) > 4096 {
		return "", ErrOPAQUE
	}
	x.mu.Lock()
	pending, ok := x.pending[token]
	delete(x.pending, token)
	x.expireLocked(time.Now())
	x.mu.Unlock()
	if !ok || !pending.expires.After(time.Now()) {
		return "", ErrOPAQUE
	}
	deserializer, err := x.configuration.Deserializer()
	if err != nil {
		return "", ErrOPAQUE
	}
	ke3, err := deserializer.KE3(request)
	if err != nil || x.server.LoginFinish(ke3, pending.clientMAC) != nil {
		return "", ErrOPAQUE
	}
	return pending.credentialID, nil
}

func (x *OpaqueExchange) expireLocked(now time.Time) {
	for token, pending := range x.pending {
		if !pending.expires.After(now) {
			delete(x.pending, token)
		}
	}
}
