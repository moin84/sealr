package authentication

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"testing"

	"github.com/bytemare/opaque"
)

type opaqueInteropFixture struct {
	AccountID             string `json:"accountID"`
	RegistrationRequest   string `json:"registrationRequest"`
	RegistrationResponse  string `json:"registrationResponse"`
	RegistrationState     string `json:"registrationState"`
	RegistrationRecord    string `json:"registrationRecord"`
	RegistrationExportKey string `json:"registrationExportKey"`
	ServerKeyMaterial     string `json:"serverKeyMaterial"`
	StartLoginRequest     string `json:"startLoginRequest"`
	LoginResponse         string `json:"loginResponse"`
	ExpectedClientMAC     string `json:"expectedClientMAC"`
	LoginState            string `json:"loginState"`
	FinishLoginRequest    string `json:"finishLoginRequest"`
	LoginExportKey        string `json:"loginExportKey"`
	Password              string `json:"password"`
}

func decodeOpaque(s string) ([]byte, error) {
	if data, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return data, nil
	}
	if data, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return data, nil
	}
	return base64.StdEncoding.DecodeString(s)
}

func encodeOpaque(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }

func TestBrowserOPAQUEInteropStages(t *testing.T) {
	stage := os.Getenv("SEALR_OPAQUE_INTEROP_STAGE")
	path := os.Getenv("SEALR_OPAQUE_INTEROP_FIXTURE")
	if stage == "" || path == "" {
		t.Skip("run tests/opaque-browser-interop.sh to exercise the browser and Go OPAQUE clients")
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var fixture opaqueInteropFixture
	if len(data) > 0 {
		if err := json.Unmarshal(data, &fixture); err != nil {
			t.Fatal(err)
		}
	}
	conf := opaque.DefaultConfiguration()
	deserializer, err := conf.Deserializer()
	if err != nil {
		t.Fatal(err)
	}
	switch stage {
	case "registration-response":
		private, public := conf.KeyGen()
		material := &opaque.ServerKeyMaterial{
			Identity: []byte("sealr-opaque-interop"), PrivateKey: private,
			PublicKeyBytes: public.Encode(), OPRFGlobalSeed: conf.GenerateOPRFSeed(),
		}
		server, err := conf.Server()
		if err != nil {
			t.Fatal(err)
		}
		if err = server.SetKeyMaterial(material); err != nil {
			t.Fatal(err)
		}
		requestBytes, err := decodeOpaque(fixture.RegistrationRequest)
		if err != nil {
			t.Fatal(err)
		}
		request, err := deserializer.RegistrationRequest(requestBytes)
		if err != nil {
			t.Fatalf("Go could not parse browser registration request: %v", err)
		}
		response, err := server.RegistrationResponse(request, []byte(fixture.AccountID), nil)
		if err != nil {
			t.Fatal(err)
		}
		fixture.ServerKeyMaterial = material.Hex()
		fixture.RegistrationResponse = encodeOpaque(response.Serialize())
	case "login-response", "login-finish":
		material, err := conf.DecodeServerKeyMaterialHex(fixture.ServerKeyMaterial)
		if err != nil {
			t.Fatal(err)
		}
		server, err := conf.Server()
		if err != nil {
			t.Fatal(err)
		}
		if err = server.SetKeyMaterial(material); err != nil {
			t.Fatal(err)
		}
		if stage == "login-response" {
			recordBytes, err := decodeOpaque(fixture.RegistrationRecord)
			if err != nil {
				t.Fatal(err)
			}
			record, err := deserializer.RegistrationRecord(recordBytes)
			if err != nil {
				t.Fatalf("Go could not parse browser registration record: %v", err)
			}
			ke1Bytes, err := decodeOpaque(fixture.StartLoginRequest)
			if err != nil {
				t.Fatal(err)
			}
			ke1, err := deserializer.KE1(ke1Bytes)
			if err != nil {
				t.Fatalf("Go could not parse browser KE1: %v", err)
			}
			clientRecord := &opaque.ClientRecord{RegistrationRecord: record, CredentialIdentifier: []byte(fixture.AccountID), ClientIdentity: []byte(fixture.AccountID)}
			ke2, output, err := server.GenerateKE2(ke1, clientRecord)
			if err != nil {
				t.Fatalf("Go rejected browser registration record or KE1: %v", err)
			}
			fixture.LoginResponse = encodeOpaque(ke2.Serialize())
			fixture.ExpectedClientMAC = encodeOpaque(output.ClientMAC)
		} else {
			ke3Bytes, err := decodeOpaque(fixture.FinishLoginRequest)
			if err != nil {
				t.Fatal(err)
			}
			ke3, err := deserializer.KE3(ke3Bytes)
			if err != nil {
				t.Fatalf("Go could not parse browser KE3: %v", err)
			}
			clientMAC, err := decodeOpaque(fixture.ExpectedClientMAC)
			if err != nil {
				t.Fatal(err)
			}
			if err := server.LoginFinish(ke3, clientMAC); err != nil {
				t.Fatalf("Go rejected browser OPAQUE login proof: %v", err)
			}
			registeredKey, err := decodeOpaque(fixture.RegistrationExportKey)
			if err != nil {
				t.Fatal(err)
			}
			loginKey, err := decodeOpaque(fixture.LoginExportKey)
			if err != nil {
				t.Fatal(err)
			}
			if string(registeredKey) != string(loginKey) {
				t.Fatal("browser OPAQUE export key changed across registration and login")
			}
		}
	default:
		t.Fatalf("unknown OPAQUE stage %q", stage)
	}
	encoded, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		t.Fatal(err)
	}
}
