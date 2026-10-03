package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"

	"github.com/moin84/sealr/cli/internal/api"
)

// Response is any generated *XxxResponse.
type Response interface{ StatusCode() int }

// Check turns a transport error or unexpected status into a readable error.
// resp is nil when err is set.
func Check(resp Response, err error, want int) error {
	if err != nil {
		return fmt.Errorf("contacting server: %w", err)
	}
	status := resp.StatusCode()
	if status == want {
		return nil
	}
	msg := errorMessage(resp)
	switch {
	case status == http.StatusUnauthorized && msg == "not logged in":
		return errors.New("your session has expired or was revoked; run `sealr login`")
	case msg != "":
		return errors.New(msg)
	case status >= 300 && status < 400:
		return fmt.Errorf("server redirected (HTTP %d); check the server URL", status)
	default:
		return fmt.Errorf("unexpected response from server (HTTP %d)", status)
	}
}

// errorMessage reads the {"error": "..."} body every generated response keeps in Body.
func errorMessage(resp Response) string {
	body := reflect.ValueOf(resp).Elem().FieldByName("Body")
	if !body.IsValid() {
		return ""
	}
	var e api.Error
	_ = json.Unmarshal(body.Bytes(), &e)
	return e.Error
}
