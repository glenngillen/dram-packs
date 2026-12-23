package reviews

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

const githubFields = `
fragment threads on PullRequestReviewThreadConnection {
  pageInfo { hasNextPage endCursor }
  nodes {
    isResolved isOutdated path
    comments(first: 30) { pageInfo { hasNextPage } nodes { author { __typename login } body createdAt state } }
  }
}`

// githubSearch finds the changes and reads their first page of threads in one
// request. The repository and its pull requests are asked for by name as well,
// because a search leaves out what the login cannot see without saying so.
const githubSearch = `
query($q: String!, $owner: String!, $name: String!, $after: String) {
  viewer { login }
  repository(owner: $owner, name: $name) { nameWithOwner parent { nameWithOwner } pullRequests(first: 1) { totalCount } }
  search(type: ISSUE, query: $q, first: 20, after: $after) {
    issueCount
    pageInfo { hasNextPage endCursor }
    nodes { ... on PullRequest {
      id number url title createdAt
      reviewThreads(first: 50) { ...threads }
      reviews(last: 50) { pageInfo { hasPreviousPage } nodes { author { __typename login } body submittedAt } }
      comments(last: 50) { pageInfo { hasPreviousPage } nodes { author { __typename login } body createdAt } }
    } }
  }
}` + githubFields

const githubMoreThreads = `
query($id: ID!, $after: String) {
  node(id: $id) { ... on PullRequest { reviewThreads(first: 50, after: $after) { ...threads } } }
}` + githubFields

type githubPage struct {
	HasNextPage     bool   `json:"hasNextPage"`
	HasPreviousPage bool   `json:"hasPreviousPage"`
	EndCursor       string `json:"endCursor"`
}

type githubComment struct {
	// Author is null for a deleted account.
	Author *struct {
		Type  string `json:"__typename"`
		Login string `json:"login"`
	} `json:"author"`
	Body        string     `json:"body"`
	CreatedAt   time.Time  `json:"createdAt"`
	SubmittedAt *time.Time `json:"submittedAt"`
	State       string     `json:"state"`
}

func (m githubComment) raw() rawComment {
	c := rawComment{login: "ghost", text: m.Body, at: m.CreatedAt}
	if m.Author != nil {
		c.login, c.bot = m.Author.Login, m.Author.Type == "Bot"
	}
	if m.SubmittedAt != nil {
		c.at = *m.SubmittedAt
	}
	return c
}

type githubComments struct {
	PageInfo githubPage      `json:"pageInfo"`
	Nodes    []githubComment `json:"nodes"`
}

type githubThreads struct {
	PageInfo githubPage `json:"pageInfo"`
	Nodes    []struct {
		IsResolved bool           `json:"isResolved"`
		IsOutdated bool           `json:"isOutdated"`
		Path       string         `json:"path"`
		Comments   githubComments `json:"comments"`
	} `json:"nodes"`
}

type githubChange struct {
	ID        string         `json:"id"`
	Number    int            `json:"number"`
	URL       string         `json:"url"`
	Title     string         `json:"title"`
	CreatedAt time.Time      `json:"createdAt"`
	Threads   githubThreads  `json:"reviewThreads"`
	Reviews   githubComments `json:"reviews"`
	Comments  githubComments `json:"comments"`
}

func (c *collector) github(ctx context.Context, base string, r Repo, token string) (*found, error) {
	f := &found{path: r.Path}
	read := 0
	for after := any(nil); ; {
		var page struct {
			Viewer     struct{ Login string }
			Repository *struct {
				NameWithOwner string
				Parent        *struct{ NameWithOwner string }
			}
			Search struct {
				IssueCount int
				PageInfo   githubPage
				Nodes      []githubChange
			}
		}
		owner, name, _ := strings.Cut(f.path, "/")
		q := "repo:" + f.path + " is:pr author:@me updated:>=" + c.o.Since.UTC().Format(time.DateOnly)
		if err := c.graphql(ctx, base, token, githubSearch, map[string]any{"q": q, "owner": owner, "name": name, "after": after}, &page); err != nil {
			return f, err
		}
		if page.Repository == nil {
			return f, errNoRepo
		}
		if now := page.Repository.NameWithOwner; !strings.EqualFold(now, f.path) {
			// Renamed: a search finds only the current name.
			f.path, f.changes, read, after = now, nil, 0, nil
			continue
		}
		f.me = page.Viewer.Login
		if p := page.Repository.Parent; p != nil {
			f.parent = p.NameWithOwner
		}
		for _, n := range page.Search.Nodes {
			ch, err := c.githubChange(ctx, base, token, n)
			if err != nil {
				return f, err
			}
			f.changes = append(f.changes, ch)
		}
		read += len(page.Search.Nodes)
		if !page.Search.PageInfo.HasNextPage {
			// A search gives 1,000 results at most.
			f.truncated = page.Search.IssueCount > read
			return f, nil
		}
		after = page.Search.PageInfo.EndCursor
	}
}

func (c *collector) githubChange(ctx context.Context, base, token string, n githubChange) (rawChange, error) {
	out := rawChange{Change: Change{Number: n.Number, URL: n.URL, Title: n.Title, OpenedAt: n.CreatedAt,
		Truncated: n.Reviews.PageInfo.HasPreviousPage || n.Comments.PageInfo.HasPreviousPage}}
	for threads := n.Threads; ; {
		for _, t := range threads.Nodes {
			rt := rawThread{Thread: Thread{Kind: KindInline, Path: t.Path, Resolved: &t.IsResolved, Outdated: &t.IsOutdated}}
			for _, m := range t.Comments.Nodes {
				if m.State != "PENDING" { // a draft only its writer can see
					rt.comments = append(rt.comments, m.raw())
				}
			}
			out.Truncated = out.Truncated || t.Comments.PageInfo.HasNextPage
			out.threads = append(out.threads, rt)
		}
		if !threads.PageInfo.HasNextPage {
			break
		}
		var more struct {
			Node struct{ ReviewThreads githubThreads }
		}
		if err := c.graphql(ctx, base, token, githubMoreThreads, map[string]any{"id": n.ID, "after": threads.PageInfo.EndCursor}, &more); err != nil {
			return out, err
		}
		threads = more.Node.ReviewThreads
	}
	for _, m := range n.Reviews.Nodes {
		if m.SubmittedAt != nil {
			out.threads = append(out.threads, rawThread{Thread: Thread{Kind: KindReview}, comments: []rawComment{m.raw()}})
		}
	}
	for _, m := range n.Comments.Nodes {
		out.threads = append(out.threads, rawThread{Thread: Thread{Kind: KindConversation}, comments: []rawComment{m.raw()}})
	}
	return out, nil
}

// graphql makes one query. GitHub answers 200 with errors in the body, and
// may give part of the data with them; a part is never passed off as whole.
func (c *collector) graphql(ctx context.Context, base, token, query string, vars map[string]any, out any) error {
	answer := struct {
		Data   any
		Errors []struct{ Type, Message string }
	}{Data: out}
	h, err := c.api.call(ctx, http.MethodPost, base, token, map[string]any{"query": query, "variables": vars}, &answer)
	if err != nil {
		return err
	}
	for _, e := range answer.Errors {
		switch {
		case strings.HasPrefix(e.Type, "RATE_LIMIT"), strings.Contains(strings.ToLower(e.Message), "rate limit"):
			return rateLimited{until(h)}
		case e.Type == "NOT_FOUND", e.Type == "FORBIDDEN", e.Type == "INSUFFICIENT_SCOPES":
			// FORBIDDEN is also an organization that wants single sign-on.
			return errNoRepo
		}
	}
	if len(answer.Errors) > 0 {
		return errors.New("GitHub could not answer the query")
	}
	return nil
}
