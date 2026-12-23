// Package reviews is a reference for reading the review comments on the
// changes (pull or merge requests) a person authored, from GitHub and GitLab,
// without needing gh or glab installed. See README.md.
package reviews

import (
	"context"
	"errors"
	"fmt"
	"maps"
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
	StatusLoginRefused Status = "login_refused"
	StatusNoAccess     Status = "no_access"
	StatusRateLimited  Status = "rate_limited"
	StatusUnknownForge Status = "unknown_forge" // a host the person has not named
	StatusNoRemote     Status = "no_remote"     // nowhere for a review to be
	StatusError        Status = "error"
)

// Project is a directory the person worked in and its git remote URLs.
type Project struct {
	Name    string
	Remotes []string
}

// Report is everything one run read. It holds no reviewer names, only the
// account name of the person whose run it is.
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
	// Account is whose changes were asked for, so a token that belongs to
	// another account can be told apart from having had no reviews.
	Account string `json:"account,omitempty"`
	// Tried says why each login source was not used, for `dram doctor`.
	Tried   []string `json:"tried,omitempty"`
	Changes []Change `json:"changes,omitempty"`
	// Truncated is set when there were more changes than the forge would list.
	Truncated bool `json:"truncated,omitempty"`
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
	// Hosts are the self-managed servers and ghe.com tenants the person has
	// said may be sent a login. No other is contacted.
	Hosts map[string]Forge
	// BaseURL overrides a repository's API address, for tests.
	BaseURL func(Repo) string
}

// maxText is the longest comment kept, in runes. A longer one ends in cutMark.
const (
	maxText = 600
	cutMark = " [...]"
)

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
	// truncated is set when the forge would not list every change.
	truncated bool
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
	c := &collector{o: o, api: newAPI(o.Client), tokens: map[string]token{}, paused: map[string]error{}, names: map[string]map[string]string{}, users: map[string]*gitlabUser{}}

	type job struct {
		project string
		repo    Repo
	}
	var queue []job
	for _, p := range projects {
		known, unknown := false, map[string]bool{}
		for _, remote := range p.Remotes {
			r, ok := ParseRemote(remote, o.Hosts)
			if ok {
				known = true
				queue = append(queue, job{p.Name, r})
			} else if r.Host != "" && r.Forge == "" && !unknown[r.key()] {
				unknown[r.key()] = true
				report.Repositories = append(report.Repositories, Repository{Project: p.Name, Host: r.Host, Path: r.Path, Status: StatusUnknownForge})
			}
		}
		if !known && len(unknown) == 0 {
			report.Repositories = append(report.Repositories, Repository{Project: p.Name, Status: StatusNoRemote})
		}
	}
	first := len(report.Repositories)
	var all []*found // for report.Repositories from first on
	done := map[string]bool{}
	for i := 0; i < len(queue); i++ {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		j := queue[i]
		if done[j.repo.key()] {
			continue
		}
		done[j.repo.key()] = true
		got, f := c.repository(ctx, j.repo)
		if now := (Repo{j.repo.Forge, j.repo.Host, f.path}); now.key() != j.repo.key() {
			if done[now.key()] { // renamed, and read under its new name already
				continue
			}
			done[now.key()] = true
		}
		got.Project = j.project
		report.Repositories = append(report.Repositories, got)
		all = append(all, f)
		// A change from a fork is opened on the repository it came from.
		if f.parent != "" {
			queue = append(queue, job{j.project, Repo{j.repo.Forge, j.repo.Host, f.parent}})
		}
	}
	// Text is cleaned last, when everyone who took part anywhere is known.
	for i, f := range all {
		c.nameReviewers(report.Repositories[first+i].Host, f)
	}
	for i, f := range all {
		if r := &report.Repositories[first+i]; r.Status == StatusOK {
			r.Changes = c.changes(r.Host, f)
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
	tokens map[string]token             // by login source, host and path
	paused map[string]error             // hosts that asked for no more requests
	names  map[string]map[string]string // host, then lowercase login, to ID
	users  map[string]*gitlabUser

	reviewers int
}

// repository reads one repository. A login that finds no changes may belong to
// another account, so the rest are tried too, and the first that worked is
// kept if none finds any. What was learned is returned even on a failure,
// since the repository a fork came from may still be readable.
func (c *collector) repository(ctx context.Context, r Repo) (Repository, *found) {
	out := Repository{Forge: r.Forge, Host: r.Host, Path: r.Path, Status: StatusNoLogin}
	best := &found{path: r.Path}
	if err := c.paused[r.Host]; err != nil {
		out.Status, out.Tried = StatusRateLimited, []string{err.Error()}
		return out, best
	}
	tried := map[string]bool{}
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
		if tried[t.value] {
			continue
		}
		tried[t.value] = true
		f, err := c.fetch(ctx, r, t.value)
		if err == nil {
			if out.Status != StatusOK || len(f.changes) > 0 {
				out.Status, out.Login, out.Account, out.Path, out.Truncated = StatusOK, l.Name, f.me, f.path, f.truncated
				if f.parent == "" {
					f.parent = best.parent
				}
				best = f
			}
			if len(f.changes) > 0 {
				break
			}
			continue
		}
		out.Tried = append(out.Tried, l.Name+": "+err.Error())
		if f != nil && best.parent == "" {
			best.parent = f.parent
		}
		status, stop := StatusError, true
		var limited rateLimited
		switch {
		case errors.As(err, &limited):
			status, c.paused[r.Host] = StatusRateLimited, err
		case errors.Is(err, errNoRepo):
			status, stop = StatusNoAccess, false
		case errors.Is(err, errRefused):
			status, stop = StatusLoginRefused, false
		}
		switch {
		case out.Status == StatusOK && !stop:
			// Another login can still read it, and this one never could.
		case out.Status == StatusNoAccess && status == StatusLoginRefused:
			// That a login works but cannot see the repository says more.
		default:
			// This replaces an empty answer too: had the forge replied, this
			// login might have found changes.
			out.Status = status
		}
		if stop {
			break
		}
	}
	return out, best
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

// nameReviewers gives everyone who commented an ID that holds for the run.
func (c *collector) nameReviewers(host string, f *found) {
	if c.names[host] == nil {
		c.names[host] = map[string]string{}
	}
	names := c.names[host]
	for _, ch := range f.changes {
		for _, t := range ch.threads {
			for _, m := range t.comments {
				if l := strings.ToLower(m.login); l != strings.ToLower(f.me) && names[l] == "" {
					c.reviewers++
					names[l] = fmt.Sprintf("r%d", c.reviewers)
				}
			}
		}
	}
}

// changes keeps the threads someone else took part in during the window, with
// names replaced and text cleaned.
func (c *collector) changes(host string, f *found) []Change {
	names := maps.Clone(c.names[host])
	names[strings.ToLower(f.me)] = ByAuthor
	clean := func(s string) string {
		// One rune more than is kept shows whether there was more.
		s = c.o.Clean(maskNames(s, names), maxText+1)
		if r := []rune(s); len(r) > maxText {
			return string(r[:maxText]) + cutMark
		}
		return s
	}
	var out []Change
	for _, raw := range f.changes {
		ch := raw.Change
		ch.Title = clean(ch.Title)
		for _, rt := range raw.threads {
			t, recent := rt.Thread, false
			t.Path = clean(t.Path)
			for _, m := range rt.comments {
				if strings.TrimSpace(m.text) == "" {
					continue
				}
				by := names[strings.ToLower(m.login)]
				recent = recent || by != ByAuthor && !m.at.Before(c.o.Since)
				t.Comments = append(t.Comments, Comment{By: by, Bot: m.bot, At: m.at, Text: clean(m.text)})
			}
			if recent {
				ch.Threads = append(ch.Threads, t)
			}
		}
		if len(ch.Threads) > 0 || ch.Truncated {
			out = append(out, ch)
		}
	}
	return out
}

// Unread is how many repositories could not be read.
func (r Report) Unread() int {
	n := 0
	for _, repo := range r.Repositories {
		if repo.Status != StatusOK && repo.Status != StatusNoRemote {
			n++
		}
	}
	return n
}

// Evaluable reports whether a pattern may be judged on the report. A reason
// comes with false, and with true when only some repositories could be read.
// A run that could read nothing says so, never "no comments".
func (r Report) Evaluable() (bool, string) {
	counts := map[Status]int{}
	for _, repo := range r.Repositories {
		counts[repo.Status]++
	}
	why := "no project has a remote"
	for _, s := range []struct {
		status Status
		why    string
	}{
		{StatusDisabled, "reading review comments is turned off"},
		{StatusRateLimited, "the forge asked for no more requests for now"},
		{StatusError, "the forge could not be read"},
		{StatusNoAccess, "no login found can see the repository"},
		{StatusLoginRefused, "the login found was refused: it has expired, or may not read the API"},
		{StatusNoLogin, "no login for the forge was found"},
		{StatusUnknownForge, "the host is not one you have named as GitHub or GitLab"},
	} {
		if counts[s.status] > 0 {
			why = s.why
			break
		}
	}
	unread := r.Unread()
	switch {
	case counts[StatusOK] == 0:
		return false, why
	case unread > 0:
		return true, fmt.Sprintf("%d of %d repositories could not be read: %s", unread, unread+counts[StatusOK], why)
	}
	return true, ""
}
