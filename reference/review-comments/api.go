package reviews

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// maxBody bounds one answer, so a broken server cannot fill memory.
const maxBody = 32 << 20

type api struct{ client *http.Client }

// newAPI wraps client so that a login follows a redirect only within the host
// it was sent to, as GitLab does for a renamed project.
func newAPI(client *http.Client) *api {
	c := http.Client{Timeout: 30 * time.Second}
	if client != nil {
		c = *client
	}
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || req.URL.Host != via[0].URL.Host || req.URL.Scheme != via[0].URL.Scheme {
			return http.ErrUseLastResponse
		}
		return nil
	}
	return &api{&c}
}

// call makes one request and decodes its JSON answer into out.
func (a *api) call(ctx context.Context, method, url, token string, body, out any) (http.Header, error) {
	var in io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		in = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, in)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "dram")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxBody {
		return nil, errors.New("the answer is too large")
	}
	switch s := res.StatusCode; {
	case s == http.StatusTooManyRequests, s == http.StatusForbidden && limited(res.Header, b):
		return nil, rateLimited{until(res.Header)}
	case s == http.StatusUnauthorized, s == http.StatusForbidden:
		return nil, fmt.Errorf("%w (HTTP %d)", errRefused, s)
	case s == http.StatusNotFound:
		return nil, errNoRepo
	case s != http.StatusOK:
		return nil, fmt.Errorf("HTTP %d", s)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return nil, errors.New("the answer is not the expected JSON")
	}
	return res.Header, nil
}

func limited(h http.Header, body []byte) bool {
	return h.Get("Retry-After") != "" || h.Get("X-RateLimit-Remaining") == "0" || strings.Contains(strings.ToLower(string(body)), "rate limit")
}

// until is when a limited host may be asked again: GitHub and GitLab name the
// reset header differently.
func until(h http.Header) time.Time {
	if n, err := strconv.Atoi(h.Get("Retry-After")); err == nil {
		return time.Now().Add(time.Duration(n) * time.Second)
	}
	for _, name := range []string{"X-RateLimit-Reset", "RateLimit-Reset"} {
		if n, err := strconv.ParseInt(h.Get(name), 10, 64); err == nil {
			return time.Unix(n, 0)
		}
	}
	return time.Time{}
}
