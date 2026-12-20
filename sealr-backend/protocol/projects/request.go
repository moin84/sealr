package projects

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"sealr/backend/protocol/identity"
)

const RequestWindow = 60

type Request struct {
	Actor, Project, Nonce string
	Time                  int64
	Append                *Event
	Signature             []byte
	Version               int `json:",omitempty"`
}

func (r Request) payload() []byte {
	r.Signature = nil
	domain := "sealr/request/v1\n"
	if r.Version == 2 {
		domain = "sealr/request/v2\n"
	}
	return append([]byte(domain), Encode(r)...)
}

func Signed(k Signer, name string, event *Event) Request {
	var b [16]byte
	rand.Read(b[:])
	r := Request{Actor: k.ID(), Project: name, Nonce: hex.EncodeToString(b[:]), Time: time.Now().Unix(), Append: event}
	r.Signature = k.Sign(r.payload())
	return r
}

func SignedV2(k Signer, name string, event *Event) Request {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return Request{}
	}
	r := Request{Actor: k.ID(), Project: name, Nonce: hex.EncodeToString(b[:]), Time: time.Now().Unix(), Append: event, Version: 2}
	r.Signature = k.Sign(r.payload())
	return r
}

func (r Request) Valid(now int64) bool {
	versionValid := r.Version == 0 || r.Version == 2
	eventVersionValid := r.Append == nil || r.Append != nil && r.Append.Version == r.Version
	return versionValid && eventVersionValid && Name.MatchString(r.Project) && len(r.Nonce) == 32 && r.Time >= now-RequestWindow && r.Time <= now+RequestWindow &&
		(r.Append == nil || r.Append.Author == r.Actor && r.Append.Project == r.Project) && identity.Verify(r.Actor, r.payload(), r.Signature)
}
