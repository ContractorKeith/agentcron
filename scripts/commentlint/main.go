package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const baselineFile = ".comment-baseline"

type comment struct {
	File string
	Line int
	Text string
}

var hashExts = map[string]bool{".sh": true, ".rb": true, ".yml": true, ".yaml": true, ".toml": true}

func main() {
	update := flag.Bool("update", false, "lower the baseline to the current counts")
	list := flag.Bool("list", false, "print every counted comment")
	flag.Parse()
	files, err := trackedFiles()
	if err == nil {
		err = run(os.Stdout, files, *update, *list)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "commentlint:", err)
		os.Exit(1)
	}
}

func run(w io.Writer, files []string, update, list bool) error {
	var all []comment
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		found, err := comments(f, src)
		if err != nil {
			return err
		}
		all = append(all, found...)
	}
	if list {
		for _, c := range all {
			fmt.Fprintf(w, "%s:%d: %s\n", c.File, c.Line, c.Text)
		}
		return nil
	}
	counts := map[string]int{}
	for _, c := range all {
		counts[c.File]++
	}
	base, err := readBaseline(baselineFile)
	if err != nil {
		return err
	}
	var grew, shrank []string
	for _, f := range union(counts, base) {
		switch {
		case counts[f] > base[f]:
			grew = append(grew, fmt.Sprintf("%s: %d comments, baseline %d", f, counts[f], base[f]))
		case counts[f] < base[f]:
			shrank = append(shrank, fmt.Sprintf("%s: %d comments, baseline %d", f, counts[f], base[f]))
		}
	}
	if len(grew) > 0 {
		return fmt.Errorf("comments are banned; record decisions in docs/adr instead\n  %s", strings.Join(grew, "\n  "))
	}
	if update {
		return writeBaseline(baselineFile, counts)
	}
	if len(shrank) > 0 {
		return fmt.Errorf("comments were removed; lock in the ratchet with `go run ./scripts/commentlint -update`\n  %s", strings.Join(shrank, "\n  "))
	}
	fmt.Fprintf(w, "commentlint: %d comments, none above baseline\n", len(all))
	return nil
}

func trackedFiles() ([]string, error) {
	out, err := exec.Command("git", "ls-files").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for _, f := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		ext := filepath.Ext(f)
		if ext == ".go" || ext == ".sql" || hashExts[ext] {
			files = append(files, f)
		}
	}
	return files, nil
}

func comments(name string, src []byte) ([]comment, error) {
	switch ext := filepath.Ext(name); {
	case ext == ".go":
		return goComments(name, src)
	case ext == ".sql":
		return lineComments(name, src, "--"), nil
	case hashExts[ext]:
		return lineComments(name, src, "#"), nil
	}
	return nil, nil
}

func goComments(name string, src []byte) ([]comment, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, name, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var found []comment
	for _, g := range f.Comments {
		for _, c := range g.List {
			if isGoDirective(c.Text) {
				continue
			}
			found = append(found, comment{name, fs.Position(c.Pos()).Line, firstLine(c.Text)})
		}
	}
	return found, nil
}

func isGoDirective(text string) bool {
	for _, p := range []string{"//go:", "//nolint", "//lint:", "// Code generated"} {
		if strings.HasPrefix(text, p) {
			return true
		}
	}
	return false
}

func lineComments(name string, src []byte, marker string) []comment {
	var found []comment
	sc := bufio.NewScanner(strings.NewReader(string(src)))
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if n == 1 && strings.HasPrefix(line, "#!") {
			continue
		}
		if isLineDirective(strings.TrimSpace(line)) {
			continue
		}
		if at := commentStart(line, marker); at >= 0 {
			found = append(found, comment{name, n, strings.TrimSpace(line[at:])})
		}
	}
	return found
}

func isLineDirective(line string) bool {
	return strings.HasPrefix(line, "# frozen_string_literal:") || strings.HasPrefix(line, "# shellcheck ")
}

func commentStart(line, marker string) int {
	var quote byte
	for i := 0; i < len(line); i++ {
		ch := line[i]
		switch {
		case quote != 0:
			if ch == '\\' && quote == '"' {
				i++
			} else if ch == quote {
				quote = 0
			}
		case ch == '\\':
			i++
		case ch == '\'' || ch == '"':
			quote = ch
		case strings.HasPrefix(line[i:], marker) && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return i
		}
	}
	return -1
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return strings.TrimSpace(s)
}

func readBaseline(path string) (map[string]int, error) {
	base := map[string]int{}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return base, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		count, file, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(count)
		if err != nil {
			return nil, fmt.Errorf("%s: bad line %q", path, line)
		}
		base[file] = n
	}
	return base, nil
}

func writeBaseline(path string, counts map[string]int) error {
	var b strings.Builder
	for _, f := range union(counts, nil) {
		if counts[f] > 0 {
			fmt.Fprintf(&b, "%d %s\n", counts[f], f)
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func union(a, b map[string]int) []string {
	seen := map[string]bool{}
	for k := range a {
		seen[k] = true
	}
	for k := range b {
		seen[k] = true
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
