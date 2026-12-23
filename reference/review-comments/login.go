package reviews

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Login is one place a login may be found. Token returns "" when it has none
// for the repository's host.
type Login struct {
	Name  string
	Token func(context.Context, Repo) (string, error)
}

// DefaultLogins are the sources in the order they are tried. saved returns
// the token from Dram's own login (see DeviceLogin), and may be nil. None of
// them prompts, so all are safe in a background run.
//
// Neither gh nor glab is needed. Where one is installed its login is used.
func DefaultLogins(saved func(context.Context, Repo) (string, error)) []Login {
	out := []Login{{"environment", envToken}}
	if saved != nil {
		out = append(out, Login{"dram login", saved})
	}
	return append(out, Login{"gh or glab", cliToken}, Login{"git credentials", gitToken})
}

// envToken reads the variables gh and glab read. Each is used only for the
// host it is for: a repository chooses its own remote, so sending a token to
// any host that looks like a GitLab would give it away.
func envToken(_ context.Context, r Repo) (string, error) {
	first := func(names ...string) string {
		for _, n := range names {
			if v := strings.TrimSpace(os.Getenv(n)); v != "" {
				return v
			}
		}
		return ""
	}
	switch {
	case r.Forge == GitHub && githubCloud(r.Host):
		// gh sends GH_TOKEN to any ghe.com tenant; here the tenant must be named.
		if r.Host == "github.com" || r.Host == envHost("GH_HOST") {
			return first("GH_TOKEN", "GITHUB_TOKEN"), nil
		}
	case r.Forge == GitHub && r.Host == envHost("GH_HOST"):
		return first("GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"), nil
	case r.Forge == GitLab:
		host := envHost("GITLAB_HOST")
		if host == "" {
			host = "gitlab.com"
		}
		if r.Host == host {
			return first("GITLAB_TOKEN", "GITLAB_ACCESS_TOKEN", "OAUTH_TOKEN"), nil
		}
	}
	return "", nil
}

// loginTimeout bounds a program asked for a login.
const loginTimeout = 10 * time.Second

func cliToken(ctx context.Context, r Repo) (string, error) {
	args := []string{"gh", "auth", "token", "--hostname", r.Host}
	if r.Forge == GitLab {
		args = []string{"glab", "config", "get", "token", "--host", r.Host}
	}
	if _, err := exec.LookPath(args[0]); err != nil {
		return "", errors.New(args[0] + " is not installed")
	}
	// Without these gh and glab answer with the variable for any host.
	out, err := run(ctx, "", []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN", "GITLAB_TOKEN", "GITLAB_ACCESS_TOKEN", "OAUTH_TOKEN"}, args...)
	if err != nil {
		return "", errors.New(args[0] + " has no login for " + r.Host)
	}
	return strings.TrimSpace(out), nil
}

// gitToken asks git's credential helpers for the login git itself uses over
// HTTPS. It only ever fills: git's reject would erase the person's login.
func gitToken(ctx context.Context, r Repo) (string, error) {
	in := "protocol=https\nhost=" + r.Host + "\npath=" + r.Path + ".git\n\n"
	out, err := run(ctx, in, []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_ASKPASS", "SSH_ASKPASS"},
		"git", "-c", "core.askPass=", "-c", "credential.interactive=false", "credential", "fill")
	if err != nil {
		return "", errors.New("git has no saved login for " + r.Host)
	}
	for line := range strings.Lines(out) {
		if v, ok := strings.CutPrefix(line, "password="); ok {
			return strings.TrimRight(v, "\r\n"), nil
		}
	}
	return "", nil
}

// run runs a program with no terminal, in an empty directory so that no
// repository's own git config, and no helper named in one, is read. Errors
// leave out what it printed, which may hold a login.
func run(ctx context.Context, stdin string, unset []string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()
	dir, err := os.MkdirTemp("", "dram-login-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains(unset, name)
	}), "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never", "GH_PROMPT_DISABLED=1", "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return out.String(), nil
}
