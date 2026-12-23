// Command review-comments runs the reference collector over local checkouts,
// to see what Dram would read. It prints; it stores and sends nothing.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	reviews "github.com/glenngillen/dram-packs/reference/review-comments"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "review-comments:", err)
		os.Exit(1)
	}
}

func run() error {
	days := flag.Int("days", 30, "how many days back to read")
	format := flag.String("format", "summary", "summary (no comment text), json, or prompt")
	login := flag.String("login", "", "log in through the browser first: github or gitlab")
	host := flag.String("host", "", "the host to log in to (default github.com or gitlab.com)")
	clientID := flag.String("client-id", "", "the registered app's client ID, for -login")
	hosts := map[string]reviews.Forge{}
	flag.Func("self-managed", "a server to trust with a login, as github=host or gitlab=host; may be repeated", func(v string) error {
		forge, h, _ := strings.Cut(strings.ToLower(v), "=")
		if f := reviews.Forge(forge); h != "" && (f == reviews.GitHub || f == reviews.GitLab) {
			hosts[h] = f
			return nil
		}
		return fmt.Errorf("want github=host or gitlab=host")
	})
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: review-comments [flags] <checkout>...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 || *days < 1 {
		flag.Usage()
		return fmt.Errorf("name at least one checkout, and 1 day or more")
	}
	if *format != "summary" && *format != "json" && *format != "prompt" {
		return fmt.Errorf("unknown format %q", *format)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// The login is kept for this run only. Dram would store it in the
	// system's keychain and refresh it.
	var saved func(context.Context, reviews.Repo) (string, error)
	if *login != "" {
		forge := reviews.Forge(*login)
		if forge != reviews.GitHub && forge != reviews.GitLab || *clientID == "" {
			return fmt.Errorf("-login takes github or gitlab, with -client-id")
		}
		at := *host
		if at == "" {
			at = *login + ".com"
		}
		t, err := reviews.DeviceLogin(ctx, nil, reviews.DeviceFor(forge, at, *clientID), func(page, code string) {
			fmt.Fprintf(os.Stderr, "Open %s and enter %s\n", page, code)
		})
		if err != nil {
			return err
		}
		saved = func(_ context.Context, r reviews.Repo) (string, error) {
			if r.Host != at {
				return "", nil
			}
			return t.Access, nil
		}
	}

	var projects []reviews.Project
	for _, dir := range flag.Args() {
		remotes, err := remotesOf(ctx, dir)
		if err != nil {
			return err
		}
		abs, _ := filepath.Abs(dir)
		projects = append(projects, reviews.Project{Name: filepath.Base(abs), Remotes: remotes})
	}
	// Running this command is the consent Dram would keep as a setting.
	report, err := reviews.Collect(ctx, projects, reviews.Options{
		Enabled: true, Since: time.Now().AddDate(0, 0, -*days), Clean: clean, Hosts: hosts, Logins: reviews.DefaultLogins(saved),
	})
	if err != nil {
		return err
	}
	switch *format {
	case "json":
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		return e.Encode(report)
	case "prompt":
		fmt.Print("# REVIEWS\n" + report.Digest(120_000).Text)
	default:
		for _, r := range report.Repositories {
			threads := map[string]int{}
			for _, c := range r.Changes {
				for _, t := range c.Threads {
					threads[t.Kind]++
				}
			}
			fmt.Printf("%s %s/%s: %s", r.Project, r.Host, r.Path, r.Status)
			if r.Login != "" {
				fmt.Printf(" (login: %s, as %s), %d changes with comments: %d inline, %d review, %d conversation", r.Login, r.Account, len(r.Changes), threads[reviews.KindInline], threads[reviews.KindReview], threads[reviews.KindConversation])
			}
			fmt.Println()
			for _, t := range r.Tried {
				fmt.Println("  tried", t)
			}
		}
	}
	switch ok, why := report.Evaluable(); {
	case !ok:
		fmt.Fprintln(os.Stderr, "unevaluable:", why)
	case why != "":
		fmt.Fprintln(os.Stderr, "partial:", why)
	}
	return nil
}

func remotesOf(ctx context.Context, dir string) ([]string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "remote", "-v").Output()
	if err != nil {
		return nil, fmt.Errorf("%s: not a git checkout that can be read", dir)
	}
	var remotes []string
	for line := range strings.Lines(string(out)) {
		if f := strings.Fields(line); len(f) >= 3 && f[2] == "(fetch)" {
			remotes = append(remotes, f[1])
		}
	}
	return remotes, nil
}

// clean stands in for Dram's sessions.ClipPersonal, which masks far more.
// Never ship this one.
var secrets = regexp.MustCompile(`(?i)\b(?:gh[pousr]_\w{15,}|github_pat_\w{15,}|glpat-[\w-]{15,}|sk-[\w-]{12,}|AKIA[A-Z0-9]{16}|[\w.%+-]+@[\w.-]+\.[a-z]{2,})\b`)

func clean(s string, n int) string {
	s = secrets.ReplaceAllString(s, "[REDACTED]")
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
