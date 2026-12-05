package config

import "testing"

func TestLazyStoreOpensOnFirstUseOnly(t *testing.T) {
	opened := 0
	s := LazyStore(func() Store { opened++; return fileStore{path: t.TempDir() + "/credentials.json"} })
	if opened != 0 {
		t.Fatalf("the store was opened %d times before anything asked it", opened)
	}
	if _, _, err := s.Get("default"); err != nil {
		t.Fatal(err)
	}
	_ = s.Where()
	if opened != 1 {
		t.Fatalf("the store was opened %d times, want once", opened)
	}
}
