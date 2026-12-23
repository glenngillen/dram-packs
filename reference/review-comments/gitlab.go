package reviews

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

type gitlabUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Bot      bool   `json:"bot"`
}

type gitlabNote struct {
	Type       string     `json:"type"` // DiffNote on the diff
	Body       string     `json:"body"`
	Author     gitlabUser `json:"author"`
	CreatedAt  time.Time  `json:"created_at"`
	System     bool       `json:"system"`
	Resolvable bool       `json:"resolvable"`
	Resolved   bool       `json:"resolved"`
	Position   *struct {
		NewPath string `json:"new_path"`
		OldPath string `json:"old_path"`
	} `json:"position"`
}

// gitlabBot is the username GitLab gives a project or group access token.
var gitlabBot = regexp.MustCompile(`^(?:project|group)_\d+_bot`)

func (c *collector) gitlab(ctx context.Context, base string, r Repo, token string) (*found, error) {
	me := c.users[r.Host+"\x00"+token]
	if me == nil {
		me = &gitlabUser{}
		if _, err := c.api.call(ctx, http.MethodGet, base+"/user", token, nil, me); err != nil {
			return nil, err
		}
		c.users[r.Host+"\x00"+token] = me
	}
	var project struct {
		ID     int    `json:"id"`
		Path   string `json:"path_with_namespace"`
		Access string `json:"merge_requests_access_level"`
		// Parent is left out when the login cannot see it.
		Parent *struct {
			Path string `json:"path_with_namespace"`
		} `json:"forked_from_project"`
	}
	if _, err := c.api.call(ctx, http.MethodGet, base+"/projects/"+url.PathEscape(r.Path), token, nil, &project); err != nil {
		return nil, seen(err)
	}
	f := &found{path: project.Path, me: me.Username}
	if project.Parent != nil {
		f.parent = project.Parent.Path
	}
	// Turned off, as a fork may have it, there are none to review. GitLab then
	// hides old ones from everyone, so there is nothing to report as unread.
	if project.Access == "disabled" {
		return f, nil
	}
	changes := fmt.Sprintf("%s/projects/%d/merge_requests", base, project.ID)
	type change struct {
		IID       int       `json:"iid"`
		URL       string    `json:"web_url"`
		Title     string    `json:"title"`
		CreatedAt time.Time `json:"created_at"`
		Notes     int       `json:"user_notes_count"`
	}
	q := url.Values{"scope": {"all"}, "state": {"all"}, "author_id": {fmt.Sprint(me.ID)}, "updated_after": {c.o.Since.UTC().Format(time.RFC3339)}, "order_by": {"created_at"}}
	mrs, err := pages[change](ctx, c.api, changes, q, token)
	if err != nil {
		return f, seen(err)
	}
	for _, mr := range mrs {
		if mr.Notes == 0 {
			continue
		}
		discussions, err := pages[struct {
			Notes []gitlabNote `json:"notes"`
		}](ctx, c.api, fmt.Sprintf("%s/%d/discussions", changes, mr.IID), url.Values{}, token)
		if err != nil {
			return f, seen(err)
		}
		raw := rawChange{Change: Change{Number: mr.IID, URL: mr.URL, Title: mr.Title, OpenedAt: mr.CreatedAt}}
		for _, d := range discussions {
			t := rawThread{Thread: Thread{Kind: KindConversation}}
			for _, n := range d.Notes {
				if n.System { // GitLab's own record of a push, label or approval
					continue
				}
				if n.Type == "DiffNote" {
					t.Kind = KindInline
				}
				if p := n.Position; p != nil && t.Path == "" {
					if t.Path = p.NewPath; t.Path == "" {
						t.Path = p.OldPath
					}
				}
				if n.Resolvable {
					// A thread is resolved when all of its notes are.
					all := n.Resolved && (t.Resolved == nil || *t.Resolved)
					t.Resolved = &all
				}
				bot, err := c.gitlabIsBot(ctx, base, r.Host, token, n.Author)
				if err != nil {
					return f, err
				}
				t.comments = append(t.comments, rawComment{login: n.Author.Username, bot: bot, text: n.Body, at: n.CreatedAt})
			}
			raw.threads = append(raw.threads, t)
		}
		f.changes = append(f.changes, raw)
	}
	return f, nil
}

// seen turns a refusal for one project into no access: the login itself has
// already worked.
func seen(err error) error {
	if errors.Is(err, errRefused) {
		return errNoRepo
	}
	return err
}

// gitlabIsBot asks for the account once, since a note does not say. An
// account that cannot be read is judged by its name alone.
func (c *collector) gitlabIsBot(ctx context.Context, base, host, token string, u gitlabUser) (bool, error) {
	if gitlabBot.MatchString(u.Username) {
		return true, nil
	}
	k := fmt.Sprintf("%s\x00user\x00%d", host, u.ID)
	if c.users[k] == nil {
		full := &gitlabUser{}
		_, err := c.api.call(ctx, http.MethodGet, fmt.Sprintf("%s/users/%d", base, u.ID), token, nil, full)
		var limited rateLimited
		if errors.As(err, &limited) || ctx.Err() != nil {
			return false, err
		}
		c.users[k] = full
	}
	return c.users[k].Bot, nil
}

// pages reads every page of a list.
func pages[T any](ctx context.Context, a *api, to string, q url.Values, token string) ([]T, error) {
	var out []T
	q.Set("per_page", "100")
	for page := "1"; page != ""; {
		q.Set("page", page)
		var got []T
		h, err := a.call(ctx, http.MethodGet, to+"?"+q.Encode(), token, nil, &got)
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
		next := h.Get("X-Next-Page")
		if next == page {
			return nil, errors.New("the list does not end")
		}
		page = next
	}
	return out, nil
}
