package main

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/localsearch/cli/internal/index"
	"github.com/localsearch/cli/internal/query"
)

func TestIndexRescanRemovesDeletedFileFromPersistedSearch(t *testing.T) {
	setTestIndexHome(t)
	root := t.TempDir()
	deletedPath := writeTestFile(t, root, "deleted.txt", "vanishedtoken")
	keptPath := writeTestFile(t, root, "kept.txt", "survivingtoken")

	runIndex([]string{root})
	before := loadTestIndex(t)
	assertSearchPaths(t, before, "vanishedtoken", deletedPath)

	if err := os.Remove(deletedPath); err != nil {
		t.Fatal(err)
	}
	runIndex([]string{root})

	after := loadTestIndex(t)
	if after.DocumentCount() != 1 {
		t.Fatalf("expected one document after rescan, got %d", after.DocumentCount())
	}
	if _, ok := after.GetDocumentByPath(deletedPath); ok {
		t.Fatalf("deleted file %q remains in persisted index", deletedPath)
	}
	if postings, ok := after.GetPostings("vanishedtoken"); ok || len(postings) != 0 {
		t.Fatalf("deleted file postings remain: %#v", postings)
	}
	assertSearchPaths(t, after, "vanishedtoken")
	assertSearchPaths(t, after, "survivingtoken", keptPath)
}
func TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot(t *testing.T) {
	setTestIndexHome(t)
	parent := t.TempDir()
	root := filepath.Join(parent, "notes")
	otherRoot := filepath.Join(parent, "other")
	similarRoot := filepath.Join(parent, "notes-backup")
	deletedPath := writeTestFile(t, root, "deleted.txt", "rootdeletiontoken")
	otherPath := writeTestFile(t, otherRoot, "other.txt", "otherroottoken")
	similarPath := writeTestFile(t, similarRoot, "similar.txt", "similarprefixtoken")

	runIndex([]string{root})
	runIndex([]string{otherRoot})
	runIndex([]string{similarRoot})
	if err := os.Remove(deletedPath); err != nil {
		t.Fatal(err)
	}
	runIndex([]string{root})

	idx := loadTestIndex(t)
	if idx.DocumentCount() != 2 {
		t.Fatalf("expected only the deleted root document to be removed, got %d documents", idx.DocumentCount())
	}
	assertSearchPaths(t, idx, "rootdeletiontoken")
	assertSearchPaths(t, idx, "otherroottoken", otherPath)
	assertSearchPaths(t, idx, "similarprefixtoken", similarPath)
}

func TestIndexRescanReconcilesDeletesWithForceAndUpdates(t *testing.T) {
	for _, force := range []bool{false, true} {
		name := "incremental"
		if force {
			name = "force"
		}
		t.Run(name, func(t *testing.T) {
			setTestIndexHome(t)
			root := t.TempDir()
			deletedPath := writeTestFile(t, root, "deleted.txt", "olddeletedtoken")
			updatedPath := writeTestFile(t, root, "updated.txt", "oldupdatetoken")
			runIndex([]string{root})

			if err := os.Remove(deletedPath); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, root, "updated.txt", "newupdatetoken")
			args := []string{root}
			if force {
				args = []string{"-force", root}
			}
			runIndex(args)

			idx := loadTestIndex(t)
			if idx.DocumentCount() != 1 {
				t.Fatalf("expected one document after update and deletion, got %d", idx.DocumentCount())
			}
			assertSearchPaths(t, idx, "olddeletedtoken")
			assertSearchPaths(t, idx, "oldupdatetoken")
			assertSearchPaths(t, idx, "newupdatetoken", updatedPath)
		})
	}
}
func setTestIndexHome(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return absPath
}

func loadTestIndex(t *testing.T) *index.Index {
	t.Helper()
	idx, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func assertSearchPaths(t *testing.T, idx *index.Index, queryText string, want ...string) {
	t.Helper()
	parser := query.NewParser(queryText)
	ast, err := parser.Parse()
	if err != nil {
		t.Fatal(err)
	}
	matches := query.NewEvaluator(idx).Evaluate(ast)
	got := make([]string, 0, len(matches))
	for _, match := range matches {
		doc, ok := idx.GetDocument(match.DocID)
		if !ok {
			t.Fatalf("search returned missing document ID %d", match.DocID)
		}
		got = append(got, doc.Path)
	}
	sort.Strings(got)
	sort.Strings(want)
	if len(got) != len(want) {
		t.Fatalf("search %q returned %v, want %v", queryText, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("search %q returned %v, want %v", queryText, got, want)
		}
	}
}
