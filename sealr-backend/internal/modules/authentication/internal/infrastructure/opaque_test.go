package authentication

import (
	"bytes"
	"errors"
	"testing"

	"github.com/bytemare/opaque"
)

func TestOPAQUETestExchangeProducesStableExportKey(t *testing.T) {
	conf := opaque.DefaultConfiguration()
	server, err := conf.Server()
	if err != nil {
		t.Fatal(err)
	}
	private, public := conf.KeyGen()
	keyMaterial := &opaque.ServerKeyMaterial{
		Identity:       []byte("sealr-test-server"),
		PrivateKey:     private,
		PublicKeyBytes: public.Encode(),
		OPRFGlobalSeed: conf.GenerateOPRFSeed(),
	}
	if err = server.SetKeyMaterial(keyMaterial); err != nil {
		t.Fatal(err)
	}
	clientID, serverID := []byte("account-test-01"), keyMaterial.Identity
	credentialID := []byte("stable-credential-id-test")
	password := []byte("synthetic-password-value")

	registrationClient, err := conf.Client()
	if err != nil {
		t.Fatal(err)
	}
	request, err := registrationClient.RegistrationInit(password)
	if err != nil {
		t.Fatal(err)
	}
	serverRequest, err := server.Deserialize.RegistrationRequest(request.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.RegistrationResponse(serverRequest, credentialID, nil)
	if err != nil {
		t.Fatal(err)
	}
	clientResponse, err := registrationClient.Deserialize.RegistrationResponse(response.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	registrationRecord, registrationExportKey, err := registrationClient.RegistrationFinalize(clientResponse, clientID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	stored := &opaque.ClientRecord{
		CredentialIdentifier: credentialID,
		ClientIdentity:       clientID,
		RegistrationRecord:   registrationRecord,
	}

	loginClient, err := conf.Client()
	if err != nil {
		t.Fatal(err)
	}
	ke1, err := loginClient.GenerateKE1(password)
	if err != nil {
		t.Fatal(err)
	}
	serverKE1, err := server.Deserialize.KE1(ke1.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	ke2, serverOutput, err := server.GenerateKE2(serverKE1, stored)
	if err != nil {
		t.Fatal(err)
	}
	clientKE2, err := loginClient.Deserialize.KE2(ke2.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	ke3, _, loginExportKey, err := loginClient.GenerateKE3(clientKE2, clientID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	serverKE3, err := server.Deserialize.KE3(ke3.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	if err = server.LoginFinish(serverKE3, serverOutput.ClientMAC); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(registrationExportKey, loginExportKey) {
		t.Fatal("OPAQUE export key changed between registration and login")
	}
}

func TestOpaqueExchangeConsumesLoginChallengeOnce(t *testing.T) {
	setup, err := GenerateOpaqueSetup()
	if err != nil {
		t.Fatal(err)
	}
	exchange, err := NewOpaqueExchange(setup)
	if err != nil {
		t.Fatal(err)
	}
	configuration := opaque.DefaultConfiguration()
	const accountID = "acct_opaque_exchange_test"
	const password = "synthetic-opaque-password"
	client, err := configuration.Client()
	if err != nil {
		t.Fatal(err)
	}
	request, err := client.RegistrationInit([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	responseBytes, err := exchange.RegistrationResponse(accountID, request.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	deserializer, err := configuration.Deserializer()
	if err != nil {
		t.Fatal(err)
	}
	response, err := deserializer.RegistrationResponse(responseBytes)
	if err != nil {
		t.Fatal(err)
	}
	record, registrationKey, err := client.RegistrationFinalize(response, []byte(accountID), []byte("sealr"))
	if err != nil {
		t.Fatal(err)
	}
	encodedRecord, err := exchange.ValidateRegistrationRecord(record.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	credential := OpaqueCredential{ID: accountID, ClientIdentity: accountID, RegistrationRecord: encodedRecord}
	loginClient, err := configuration.Client()
	if err != nil {
		t.Fatal(err)
	}
	ke1, err := loginClient.GenerateKE1([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	token, responseBytes, err := exchange.LoginStart(credential, ke1.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	loginResponse, err := deserializer.KE2(responseBytes)
	if err != nil {
		t.Fatal(err)
	}
	ke3, _, loginKey, err := loginClient.GenerateKE3(loginResponse, []byte(accountID), []byte("sealr"))
	if err != nil {
		t.Fatal(err)
	}
	verifiedID, err := exchange.LoginFinish(token, ke3.Serialize())
	if err != nil || verifiedID != accountID || !bytes.Equal(registrationKey, loginKey) {
		t.Fatalf("login proof failed or export key changed: id=%q err=%v", verifiedID, err)
	}
	if _, err := exchange.LoginFinish(token, ke3.Serialize()); !errors.Is(err, ErrOPAQUE) {
		t.Fatal("login challenge could be replayed")
	}
}
