package visualgo_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/visualgo-cli/visualgo"
)

const fakeHomePage = `<html><body>
<ul class="list">
<li id='bst' class="viz">
  <div class='li-wrapper'>
    <a class='thumbnail' href='https://visualgo.net/en/bst'>
      <div class='static'></div>
    </a>
    <div class='info'>
      <div class='indv-viz-control'>
        <a id='bsttext' class='indv-viz-title' href='https://visualgo.net/en/bst'>Binary Search Tree</a>
      </div>
      <div class='indv-viz-filters'>
        <span class='filter'>bst</span>
        <span class='filter'>avl</span>
        <span class='filter'>tree</span>
        <span class='filter'>ds</span>
      </div>
    </div>
  </div>
</li>
<li id='sorting' class="viz">
  <div class='li-wrapper'>
    <a class='thumbnail' href='https://visualgo.net/en/sorting'>
    </a>
    <div class='info'>
      <div class='indv-viz-control'>
        <a id='sortingtext' class='indv-viz-title' href='https://visualgo.net/en/sorting'>Sorting</a>
      </div>
      <div class='indv-viz-filters'>
        <span class='filter'>sort</span>
        <span class='filter'>algorithm</span>
      </div>
    </div>
  </div>
</li>
</ul>
</body></html>`

func newTestClient(ts *httptest.Server) *visualgo.Client {
	cfg := visualgo.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return visualgo.NewClient(cfg)
}

func TestList(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fakeHomePage)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	algs, err := c.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(algs) != 2 {
		t.Fatalf("want 2 algorithms, got %d", len(algs))
	}
	if algs[0].Slug != "bst" {
		t.Errorf("Slug = %q, want bst", algs[0].Slug)
	}
	if algs[0].Title != "Binary Search Tree" {
		t.Errorf("Title = %q, want Binary Search Tree", algs[0].Title)
	}
	if !strings.Contains(algs[0].Tags, "bst") {
		t.Errorf("Tags = %q, want contains 'bst'", algs[0].Tags)
	}
	if algs[0].Rank != 1 {
		t.Errorf("Rank = %d, want 1", algs[0].Rank)
	}
}
