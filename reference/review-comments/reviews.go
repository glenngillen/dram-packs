// Package reviews is a reference for reading the review comments on the
// changes (pull or merge requests) a person authored, from GitHub and GitLab,
// without needing gh or glab installed. See README.md.
package reviews

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Status says how reading one repository went. Anything but StatusOK means
// its comments are unknown, which is not the same as there being none.
type Status string

const (
	StatusOK           Status = "ok"
	StatusDisabled     Status = "disabled"
	StatusNoLogin      Status = "no_login"
	StatusNoAccess     Status = "no_access"
	StatusRateLimited  Status = "rate_limited"
	StatusUnknownForge Status = "unknown_forge"
	StatusError        Status = "error"
)

// Project is a directory the person worked in and its git remote URLs.
type Project struct {
	Name    string
	Remotes []string
}

// Report is everything one run read. It holds no reviewer names.
type Report struct {
	Since        time.Time    `json:"since"`
	Repositories []Repository `json:"repositories"`
}

// Repository is what was read from one repository, and how.
type Repository struct {
	Project string `json:"project"`
	Forge   Forge  `json:"forge,omitempty"`
	Host    string `json:"host,omitempty"`
	Path    string `json:"path,omitempty"`
	Status  Status `json:"status"`
	// Login names the source of the login used, never the login itself.
	Login string `json:"login,omitempty"`
	// Tried says why each login source was not used, for `dram doctor`.
	Tried   []string `json:"tried,omitempty"`
	Changes []Change `json:"changes,omitempty"`
}

// Change is one pull or merge request the person authored.
type Change struct {
	Number   int       `json:"number"`
	URL      string    `json:"url"`
	Title    string    `json:"title"`
	OpenedAt time.Time `json:"opened_at"`
	Threads  []Thread  `json:"threads"`
	// Truncated is set when the forge held more than was read.
	Truncated bool `json:"truncated,omitempty"`
}

// Where a thread was written.
const (
	KindInline       = "inline"       // on a line or file of the diff
	KindReview       = "review"       // the summary of a submitted review
	KindConversation = "conversation" // on the change as a whole
)

// Thread is a comment and its replies.
type Thread struct {
	Kind string `json:"kind"`
	Path string `json:"path,omitempty"`
	// Resolved and Outdated are nil where the forge does not say.
	Resolved *bool     `json:"resolved,omitempty"`
	Outdated *bool     `json:"outdated,omitempty"`
	Comments []Comment `json:"comments"`
}

// Comment is one comment, its text redacted and clipped.
type Comment struct {
	// By is ByAuthor, or an ID for the reviewer that holds for this run only.
	By   string    `json:"by"`
	Bot  bool      `json:"bot,omitempty"`
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

// ByAuthor is the By of a comment the change's own author wrote.
const ByAuthor = "author"

// Options configure a run.
type Options struct {
	// Enabled is the person's consent to read other people's comments. When
	// false nothing is run and nothing is sent.
	Enabled bool
	Since   time.Time
	// Clean redacts credentials and addresses from text and keeps its first n
	// runes. In Dram this is sessions.ClipPersonal.
	Clean func(text string, n int) string
	// Logins are tried in order for each repository.
	Logins []Login
	Client *http.Client
	// Hosts adds self-managed hosts to the ones recognized by name.
	Hosts map[string]Forge
	// BaseURL overrides a repository's API address, for tests.
	BaseURL func(Repo) string
}

// maxText is the longest comment kept, in runes.
const maxText = 600

var (
	errRefused = errors.New("the login was refused")
	errNoRepo  = errors.New("the login cannot see the repository")
)

// rateLimited is a forge asking for no more requests for now.
type rateLimited struct{ until time.Time }

func (e rateLimited) Error() string {
	if e.until.IsZero() {
		return "rate limited"
	}
	return "rate limited until " + e.until.UTC().Format(time.RFC3339)
}

// found is what a forge returned for one repository, before cleaning.
type found struct {
	path    string // its current path, which a rename changes
	parent  string // the repository it was forked from
	me      string
	changes []rawChange
}

type rawChange struct {
	Change
	threads []rawThread
}

type rawThread struct {
	Thread
	comments []rawComment
}

type rawComment struct {
	login, text string
	bot         bool
	at          time.Time
}

// Collect reads the review comments on the changes the person authored in
// each project's repositories, and the repositories those were forked from.
// A repository that cannot be read is reported, and never stops the others.
func Collect(ctx context.Context, projects []Project, o Options) (Report, error) {
	report := Report{Since: o.Since}
	if !o.Enabled {
		for _, p := range projects {
			report.Repositories = append(report.Repositories, Repository{Project: p.Name, Status: StatusDisabled})
		}
		return report, nil
	}
	if o.Clean == nil {
		return report, errors.New("reviews: Options.Clean is required, so comments are never kept unredacted")
	}
	if o.Since.IsZero() {
		return report, errors.New("reviews: Options.Since is required")
	}
	c := &collector{o: o, api: newAPI(o.Client), tokens: map[string]token{}, paused: map[string]error{}, names: map[string]string{}, users: map[string]*gitlabUser{}}

	type job struct {
		project string
		repo    Repo
	}
	var queue []job
	seen := map[string]bool{}
	push := func(project string, r Repo) {
		if !seen[r.key()] {
			seen[r.key()] = true
			queue = append(queue, job{project, r})
		}
	}
	for _, p := range projects {
		known := false
		for _, remote := range p.Remotes {
			if r, ok := ParseRemote(remote, o.Hosts); ok {
				known = true
				push(p.Name, r)
			}
		}
		if !known {
			report.Repositories = append(report.Repositories, Repository{Project: p.Name, Status: StatusUnknownForge})
		}
	}
	for i := 0; i < len(queue); i++ {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		j := queue[i]
		got, f := c.repository(ctx, j.repo)
		got.Project = j.project
		report.Repositories = append(report.Repositories, got)
		if f == nil {
			continue
		}
		seen[Repo{j.repo.Forge, j.repo.Host, f.path}.key()] = true
		// A change from a fork is opened on the repository it came from.
		if f.parent != "" {
			push(j.project, Repo{j.repo.Forge, j.repo.Host, f.parent})
		}
	}
	return report, nil
}

type token struct {
	value string
	err   error
}

type collector struct {
	o      Options
	api    *api
	tokens map[string]token // by login source, host and path
	paused map[string]error // hosts that asked for no more requests
	names  map[string]string
	users  map[string]*gitlabUser
}

// repository reads one repository with the first login that can see it.
func (c *collector) repository(ctx context.Context, r Repo) (Repository, *found) {
	out := Repository{Forge: r.Forge, Host: r.Host, Path: r.Path, Status: StatusNoLogin}
	if err := c.paused[r.Host]; err != nil {
		out.Status, out.Tried = StatusRateLimited, []string{err.Error()}
		return out, nil
	}
	for _, l := range c.o.Logins {
		t := c.token(ctx, l, r)
		if t.err != nil || t.value == "" {
			why := "none"
			if t.err != nil {
				why = t.err.Error()
			}
			out.Tried = append(out.Tried, l.Name+": "+why)
			continue
		}
		f, err := c.fetch(ctx, r, t.value)
		if err == nil {
			out.Status, out.Login, out.Path = StatusOK, l.Name, f.path
			out.Changes = c.changes(r.Host, f)
			return out, f
		}
		out.Tried = append(out.Tried, l.Name+": "+err.Error())
		var limited rateLimited
		switch {
		case errors.As(err, &limited):
			out.Status, c.paused[r.Host] = StatusRateLimited, err
			return out, nil
		case errors.Is(err, errNoRepo):
			out.Status = StatusNoAccess
		case errors.Is(err, errRefused):
			// Another source may hold a better login.
		default:
			out.Status = StatusError
			return out, nil
		}
	}
	return out, nil
}

func (c *collector) token(ctx context.Context, l Login, r Repo) token {
	k := l.Name + "\x00" + r.key()
	t, ok := c.tokens[k]
	if !ok {
		t.value, t.err = l.Token(ctx, r)
		c.tokens[k] = t
	}
	return t
}

func (c *collector) fetch(ctx context.Context, r Repo, token string) (*found, error) {
	base := r.apiURL()
	if c.o.BaseURL != nil {
		base = c.o.BaseURL(r)
	}
	switch r.Forge {
	case GitHub:
		return c.github(ctx, base, r, token)
	case GitLab:
		return c.gitlab(ctx, base, r, token)
	}
	return nil, fmt.Errorf("no reader for %q", r.Forge)
}

// changes keeps the threads someone else took part in during the window, with
// names replaced and text cleaned.
func (c *collector) changes(host string, f *found) []Change {
	var out []Change
	for _, raw := range f.changes {
		names := map[string]string{strings.ToLower(f.me): ByAuthor}
		for _, t := range raw.threads {
			for _, m := range t.comments {
				if l := strings.ToLower(m.login); names[l] == "" {
					names[l] = c.reviewer(host, l)
				}
			}
		}
		ch := raw.Change
		ch.Title = c.o.Clean(maskNames(ch.Title, names), maxText)
		for _, rt := range raw.threads {
			t, recent, reviewed := rt.Thread, false, false
			for _, m := range rt.comments {
				if strings.TrimSpace(m.text) == "" {
					continue
				}
				by := names[strings.ToLower(m.login)]
				if by != ByAuthor {
					reviewed = true
					recent = recent || !m.at.Before(c.o.Since)
				}
				t.Comments = append(t.Comments, Comment{By: by, Bot: m.bot, At: m.at, Text: c.o.Clean(maskNames(m.text, names), maxText)})
			}
			if reviewed && recent {
				ch.Threads = append(ch.Threads, t)
			}
		}
		if len(ch.Threads) > 0 || ch.Truncated {
			out = append(out, ch)
		}
	}
	return out
}

func (c *collector) reviewer(host, login string) string {
	k := host + "\x00" + login
	if c.names[k] == "" {
		c.names[k] = fmt.Sprintf("r%d", len(c.names)+1)
	}
	return c.names[k]
}

// Evaluable reports whether a pattern may be judged on the report, and if
// not, why. A run that could read nothing says so, never "no comments".
func (r Report) Evaluable() (bool, string) {
	counts := map[Status]int{}
	for _, repo := range r.Repositories {
		counts[repo.Status]++
	}
	if counts[StatusOK] > 0 {
		return true, ""
	}
	for _, s := range []struct {
		status Status
		why    string
	}{
		{StatusDisabled, "reading review comments is turned off"},
		{StatusRateLimited, "the forge asked for no more requests for now"},
		{StatusError, "the forge could not be read"},
		{StatusNoAccess, "no login found can see these repositories"},
		{StatusNoLogin, "no login for the forge was found"},
		{StatusUnknownForge, "no project has a GitHub or GitLab remote"},
	} {
		if counts[s.status] > 0 {
			return false, s.why
		}
	}
	return false, "no projects in the window"
}
