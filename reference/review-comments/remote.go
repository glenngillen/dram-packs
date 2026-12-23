package reviews

import (
	"net/url"
	"os"
	"regexp"
	"strings"
)

// Forge is a code host's product.
type Forge string

const (
	GitHub Forge = "github"
	GitLab Forge = "gitlab"
)

// Repo is a repository on a forge.
type Repo struct {
	Forge Forge
	Host  string // with a port when the remote is HTTPS on one
	Path  string
}

func (r Repo) key() string { return strings.ToLower(r.Host + "/" + r.Path) }

// apiURL is where the repository's API is: REST v4 on GitLab, GraphQL on
// GitHub, whose address differs between github.com, ghe.com and a server.
func (r Repo) apiURL() string {
	switch {
	case r.Forge == GitLab:
		return "https://" + r.Host + "/api/v4"
	case githubCloud(r.Host):
		return "https://api." + r.Host + "/graphql"
	}
	return "https://" + r.Host + "/api/graphql"
}

func githubCloud(host string) bool {
	return host == "github.com" || strings.HasSuffix(host, ".ghe.com")
}

var (
	scpRemote  = regexp.MustCompile(`^(?:[^@/:]+@)?([^/:]+):(.+)$`)
	githubPath = regexp.MustCompile(`^[\w.-]+/[\w.-]+$`)
	gitlabPath = regexp.MustCompile(`^[\w.-]+(?:/[\w.-]+)+$`)
	hostName   = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?(?::\d+)?$`)
)

// sshHosts are the names forges answer SSH on when port 22 is blocked.
var sshHosts = map[string]string{"ssh.github.com": "github.com", "altssh.gitlab.com": "gitlab.com"}

// ParseRemote reads a git remote URL. It is false for a local path, and for a
// host that is neither known nor named in hosts: a remote is written by
// whoever made the repository, so an unknown host is never contacted to find
// out what it is.
func ParseRemote(remote string, hosts map[string]Forge) (Repo, bool) {
	var host, path string
	if u, err := url.Parse(remote); err == nil && u.Host != "" {
		switch u.Scheme {
		case "https", "http":
			host = u.Host
		case "ssh", "git", "git+ssh":
			host = u.Hostname() // the SSH port says nothing about the API's
		default:
			return Repo{}, false
		}
		path = u.Path
	} else if m := scpRemote.FindStringSubmatch(remote); m != nil {
		host, path = m[1], m[2]
	} else {
		return Repo{}, false
	}
	host = strings.TrimSuffix(strings.ToLower(host), ":443")
	if h, ok := sshHosts[host]; ok {
		host = h
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	r := Repo{Forge: forgeOf(host, hosts), Host: host, Path: path}
	if !hostName.MatchString(host) || strings.Contains("/"+path+"/", "/../") || strings.Contains("/"+path+"/", "/./") {
		return Repo{}, false
	}
	switch r.Forge {
	case GitHub:
		return r, githubPath.MatchString(path)
	case GitLab:
		return r, gitlabPath.MatchString(path)
	}
	return Repo{}, false
}

func forgeOf(host string, hosts map[string]Forge) Forge {
	if f, ok := hosts[host]; ok {
		return f
	}
	switch {
	case githubCloud(host), host == envHost("GH_HOST"), strings.HasPrefix(host, "github."):
		return GitHub
	case host == "gitlab.com", host == envHost("GITLAB_HOST"), strings.HasPrefix(host, "gitlab."):
		return GitLab
	}
	return ""
}

// envHost is the host a variable names, which may be written as a URL.
func envHost(name string) string {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
	if _, rest, ok := strings.Cut(v, "://"); ok {
		v = rest
	}
	v, _, _ = strings.Cut(v, "/")
	return v
}
