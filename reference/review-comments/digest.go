package reviews

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// mention is an @name, which is masked only when it names someone who took
// part, so @Override and @types/node are left as code.
var mention = regexp.MustCompile(`@([A-Za-z0-9_][A-Za-z0-9_.-]*)`)

func maskNames(s string, names map[string]string) string {
	return mention.ReplaceAllStringFunc(s, func(m string) string {
		login := strings.TrimRight(m[1:], ".-")
		if id := names[strings.ToLower(login)]; id != "" {
			return "@" + id + m[1+len(login):]
		}
		return m
	})
}

// Digest is the REVIEWS data section of a prompt, and the threads in it that
// an item may cite, by label such as "R2:t1".
type Digest struct {
	Text string
	refs map[string]string // label to change
}

// InputHelp describes the section to the model, beside the code that writes
// it, as Dram's inputHelp does for the others.
const InputHelp = `REVIEWS: review comments other people and review tools left on changes (pull or merge requests) this person opened. Each change is a heading "### R1 | project #number | date opened". Each thread under it is a line "- t1 kind path [flags]", then its comments: "> r2: text" from a reviewer, "< text" from the person. r1, r2 are reviewers, "bot" is an automated one. kind is inline (on the diff), review (a review's summary) or conversation. Flags: resolved, unresolved, outdated (the code changed after the comment). Cite a thread as "R1:t1".`

// digestOrder puts comments on the code first when not everything fits.
var digestOrder = []string{KindInline, KindReview, KindConversation}

// notesRoom is kept free for the lines that say what is missing.
const notesRoom = 400

// Digest writes the report in at most limit runes, which must be more than
// notesRoom for any thread to fit. When not all do, inline threads are kept
// before summaries and conversation, and recent changes before old ones. The
// text says what was left out and what could not be read.
func (r Report) Digest(limit int) Digest {
	type entry struct {
		change, thread int
		kind           int
		text           string
	}
	type changed struct {
		Change
		head string
	}
	var changes []changed
	for _, repo := range r.Repositories {
		for _, c := range repo.Changes {
			head := fmt.Sprintf("| %s #%d | %s", oneLine(repo.Project), c.Number, c.OpenedAt.UTC().Format("2006-01-02"))
			if c.Truncated {
				head += " | more comments exist than were read"
			}
			changes = append(changes, changed{c, head})
		}
	}
	slices.SortStableFunc(changes, func(a, b changed) int { return b.OpenedAt.Compare(a.OpenedAt) })

	var all []entry
	for i, c := range changes {
		for j, t := range c.Threads {
			all = append(all, entry{i, j, slices.Index(digestOrder, t.Kind), threadText(j+1, t)})
		}
	}
	slices.SortStableFunc(all, func(a, b entry) int { return cmp.Compare(a.kind, b.kind) })
	kept, headed, size, left := map[int][]entry{}, map[int]bool{}, 0, 0
	for _, e := range all {
		n := utf8.RuneCountInString(e.text)
		if !headed[e.change] {
			n += utf8.RuneCountInString(changes[e.change].head) + len("### R9999 \n")
		}
		if size+n > limit-notesRoom {
			left++
			continue
		}
		size, headed[e.change] = size+n, true
		kept[e.change] = append(kept[e.change], e)
	}

	d := Digest{refs: map[string]string{}}
	var b strings.Builder
	partial := 0
	for i, c := range changes {
		if len(kept[i]) == 0 {
			if c.Truncated && len(c.Threads) == 0 {
				partial++
			}
			continue
		}
		fmt.Fprintf(&b, "### R%d %s\n", i+1, c.head)
		slices.SortFunc(kept[i], func(x, y entry) int { return cmp.Compare(x.thread, y.thread) })
		for _, e := range kept[i] {
			b.WriteString(e.text)
			d.refs[fmt.Sprintf("R%d:t%d", i+1, e.thread+1)] = c.URL
		}
	}
	if left > 0 {
		fmt.Fprintf(&b, "(%d more threads did not fit and cannot be cited)\n", left)
	}
	if partial > 0 {
		fmt.Fprintf(&b, "(%d more changes have comments that were not read)\n", partial)
	}
	if n := r.Unread(); n > 0 {
		fmt.Fprintf(&b, "(%d repositories could not be read: what was said there is unknown, not nothing)\n", n)
	}
	if slices.ContainsFunc(r.Repositories, func(repo Repository) bool { return repo.Truncated }) {
		b.WriteString("(a repository had more changes than could be listed)\n")
	}
	d.Text = b.String()
	return d
}

func threadText(n int, t Thread) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- t%d %s", n, t.Kind)
	if t.Path != "" {
		b.WriteString(" " + oneLine(t.Path))
	}
	if t.Resolved != nil && *t.Resolved {
		b.WriteString(" [resolved]")
	} else if t.Resolved != nil {
		b.WriteString(" [unresolved]")
	}
	if t.Outdated != nil && *t.Outdated {
		b.WriteString(" [outdated]")
	}
	b.WriteString("\n")
	for _, c := range t.Comments {
		switch {
		case c.By == ByAuthor:
			b.WriteString("  < ")
		case c.Bot:
			b.WriteString("  > " + c.By + " bot: ")
		default:
			b.WriteString("  > " + c.By + ": ")
		}
		b.WriteString(oneLine(c.Text) + "\n")
	}
	return b.String()
}

// oneLine keeps a comment on its own line, so its text can never pass for a
// heading, a label or another comment.
func oneLine(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// Verify keeps the citations that name a thread in the digest and counts the
// changes they are on: nine comments on one change are one occurrence.
func (d Digest) Verify(citations []string) (kept []string, changes int) {
	on := map[string]bool{}
	for _, c := range citations {
		if u, ok := d.refs[c]; ok && !slices.Contains(kept, c) {
			kept, on[u] = append(kept, c), true
		}
	}
	return kept, len(on)
}
