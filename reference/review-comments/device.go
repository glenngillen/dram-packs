package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Device is an app registered with a forge for the OAuth device flow, where
// the person types a short code into their browser. It uses no client secret,
// so a program that people download can hold everything it needs.
type Device struct {
	CodeURL, TokenURL string
	ClientID          string
	Scope             string
}

// DeviceFor is the device flow of a forge's host.
//
// On GitHub the client ID should be a GitHub App's, with read access to pull
// requests and nothing else; its permissions are the app's, so no scope is
// sent. An OAuth App would need "repo", which can also write. On GitLab (17.3
// or later) the scope is read_api, the least that reads discussions.
func DeviceFor(f Forge, host, clientID string) Device {
	if f == GitLab {
		return Device{"https://" + host + "/oauth/authorize_device", "https://" + host + "/oauth/token", clientID, "read_api"}
	}
	return Device{"https://" + host + "/login/device/code", "https://" + host + "/login/oauth/access_token", clientID, ""}
}

// DeviceToken is what a login gives. It belongs in the system's keychain.
type DeviceToken struct {
	Access, Refresh string
	Expires         time.Time // zero when it does not
}

type deviceAnswer struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	AccessToken     string `json:"access_token"`
	RefreshToken    string `json:"refresh_token"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Error           string `json:"error"`
}

// DeviceLogin runs the flow, calling show with the page to open and the code
// to type there. It needs a person, so it never belongs in a background run.
func DeviceLogin(ctx context.Context, client *http.Client, d Device, show func(page, code string)) (DeviceToken, error) {
	client = newAPI(client).client
	form := url.Values{"client_id": {d.ClientID}}
	if d.Scope != "" {
		form.Set("scope", d.Scope)
	}
	start, err := postForm(ctx, client, d.CodeURL, form)
	if err != nil {
		return DeviceToken{}, err
	}
	if start.DeviceCode == "" {
		return DeviceToken{}, fmt.Errorf("device login could not start: %s", start.Error)
	}
	if u, err := url.Parse(start.VerificationURI); err != nil || u.Scheme != "https" {
		return DeviceToken{}, errors.New("device login gave a page that is not https")
	}
	show(start.VerificationURI, start.UserCode)

	wait := time.Duration(max(start.Interval, 1)) * time.Second
	if start.Interval == 0 {
		wait = 5 * time.Second
	}
	if start.ExpiresIn <= 0 {
		start.ExpiresIn = 900
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(start.ExpiresIn)*time.Second)
	defer cancel()
	poll := url.Values{"client_id": {d.ClientID}, "device_code": {start.DeviceCode}, "grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}}
	for failed := 0; ; {
		select {
		case <-ctx.Done():
			return DeviceToken{}, fmt.Errorf("device login was not finished: %w", ctx.Err())
		case <-time.After(wait):
		}
		a, err := postForm(ctx, client, d.TokenURL, poll)
		if err != nil {
			// The person may be typing the code: one bad answer is not the end.
			if failed++; failed == 5 {
				return DeviceToken{}, err
			}
			continue
		}
		failed = 0
		switch a.Error {
		case "authorization_pending":
		case "slow_down":
			wait += 5 * time.Second
		case "":
			if a.AccessToken == "" {
				return DeviceToken{}, errors.New("device login gave no token")
			}
			t := DeviceToken{Access: a.AccessToken, Refresh: a.RefreshToken}
			if a.ExpiresIn > 0 {
				t.Expires = time.Now().Add(time.Duration(a.ExpiresIn) * time.Second)
			}
			return t, nil
		default:
			return DeviceToken{}, fmt.Errorf("device login failed: %s", a.Error)
		}
	}
}

// postForm sends a form and reads the JSON answer. A pending login is an
// error status on GitLab and a 200 on GitHub, so the body decides.
func postForm(ctx context.Context, client *http.Client, to string, form url.Values) (deviceAnswer, error) {
	var a deviceAnswer
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, to, strings.NewReader(form.Encode()))
	if err != nil {
		return a, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return a, err
	}
	defer res.Body.Close()
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&a); err != nil {
		return a, fmt.Errorf("device login: unexpected answer (HTTP %d)", res.StatusCode)
	}
	if res.StatusCode >= 400 && a.Error == "" {
		return a, fmt.Errorf("device login: HTTP %d", res.StatusCode)
	}
	return a, nil
}
