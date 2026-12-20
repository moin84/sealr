package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/bytemare/opaque"
	"golang.org/x/term"

	"sealr/cli/internal/identity"
)

var loginCSRF = regexp.MustCompile(`name="csrf_token" value="([A-Za-z0-9_-]{40,})"`)

type loginChallenge struct{ Token, Response string }
type loginResult struct {
	User              struct{ ID, Name, Email, Role string }
	IdentityID        string
	EncryptedIdentity []byte
}

// Login authenticates against the browser account service with OPAQUE and
// stores the same client identity in the private CLI directory.
func Login(home, email, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") || len(email) > 254 || len(password) < 8 || len(password) > 1024 {
		return errors.New("valid account email and password are required")
	}
	path := filepath.Join(home, "identity.age")
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return errors.New("a local identity already exists; back it up before signing in")
	}
	origin, err := endpoint(os.Getenv("SEALR_URL"))
	if err != nil {
		return err
	}
	u, err := url.Parse(origin)
	if err != nil {
		return err
	}
	u.Path = "/"
	jar, err := cookiejar.New(nil)
	if err != nil {
		return err
	}
	client := &http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ctx := context.Background()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return errors.New("could not reach the Sealr account service")
	}
	page, readErr := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	response.Body.Close()
	if readErr != nil || response.StatusCode != http.StatusOK {
		return errors.New("could not load the secure sign-in page")
	}
	csrfMatch := loginCSRF.FindSubmatch(page)
	if len(csrfMatch) != 2 {
		return errors.New("secure sign-in is unavailable")
	}
	csrf := string(csrfMatch[1])

	configuration := opaque.DefaultConfiguration()
	opaqueClient, err := configuration.Client()
	if err != nil {
		return errors.New("secure sign-in could not initialize")
	}
	start, err := opaqueClient.GenerateKE1([]byte(password))
	if err != nil {
		return errors.New("secure sign-in could not start")
	}
	var challenge loginChallenge
	if err := loginPost(client, origin+"/api/opaque/login/start", csrf, struct{ Email, Request string }{
		Email: email, Request: base64.RawURLEncoding.EncodeToString(start.Serialize()),
	}, &challenge); err != nil {
		return err
	}
	responseBytes, err := base64.RawURLEncoding.DecodeString(challenge.Response)
	if err != nil {
		return errors.New("secure sign-in returned an invalid challenge")
	}
	deserializer, err := configuration.Deserializer()
	if err != nil {
		return errors.New("secure sign-in could not initialize")
	}
	ke2, err := deserializer.KE2(responseBytes)
	if err != nil {
		return errors.New("invalid email or password")
	}
	ke3, _, exportKey, err := opaqueClient.GenerateKE3(ke2, []byte(email), []byte("sealr"))
	if err != nil {
		return errors.New("invalid email or password")
	}
	var result loginResult
	if err := loginPost(client, origin+"/api/opaque/login/finish", csrf, struct{ Token, Request string }{
		Token: challenge.Token, Request: base64.RawURLEncoding.EncodeToString(ke3.Serialize()),
	}, &result); err != nil {
		return err
	}
	keys, err := identity.UnlockAccountIdentity(exportKey, result.User.ID, result.EncryptedIdentity)
	if err != nil || keys.ID() != result.IdentityID {
		return errors.New("account identity bundle could not be verified")
	}
	localPassphrase, err := passphrase(true)
	if err != nil {
		return err
	}
	locked, err := keys.Lock(localPassphrase)
	if err != nil {
		return err
	}
	if err := replace(path, locked); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Signed in as", result.User.Email)
	return nil
}

func loginPost(client *http.Client, target, csrf string, payload, output any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(data))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		return errors.New("secure sign-in request failed")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return errors.New("secure sign-in response failed")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var failure struct{ Error string }
		if json.Unmarshal(body, &failure) == nil && failure.Error != "" {
			return errors.New(failure.Error)
		}
		return errors.New("invalid email or password")
	}
	if err := json.Unmarshal(body, output); err != nil {
		return errors.New("secure sign-in returned an invalid response")
	}
	return nil
}

func loginPassword() (string, error) {
	if path := os.Getenv("SEALR_PASSWORD_FILE"); path != "" {
		value, err := read(path, 4096)
		return strings.TrimSuffix(string(value), "\n"), err
	}
	fmt.Fprint(os.Stderr, "Account password: ")
	value, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(value), err
}
