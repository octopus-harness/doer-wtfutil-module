package doer

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchSummary_AggregatesCounts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/todo_lists" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"todo_lists":[
			{"id": 1, "title": "Inbox", "done_count": 3, "total_count": 18},
			{"id": 2, "title": "Content Ideas", "done_count": 0, "total_count": 3}
		]}`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL + "/")
	summary, err := client.FetchSummary(context.Background())
	if err != nil {
		t.Fatalf("FetchSummary failed: %v", err)
	}

	if summary.TotalDone != 3 {
		t.Errorf("expected TotalDone=3, got %d", summary.TotalDone)
	}
	if summary.TotalNotDone != 18 {
		t.Errorf("expected TotalNotDone=18, got %d", summary.TotalNotDone)
	}
	if summary.Total != 21 {
		t.Errorf("expected Total=21, got %d", summary.Total)
	}
	if len(summary.Lists) != 2 {
		t.Errorf("expected 2 lists, got %d", len(summary.Lists))
	}
}

func TestFetchSummary_ComputesFromItemsFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"todo_lists":[
			{"id": 1, "title": "Sprint", "items": [{"done": true}, {"done": false}, {"done": true}]}
		]}`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL)
	summary, err := client.FetchSummary(context.Background())
	if err != nil {
		t.Fatalf("FetchSummary failed: %v", err)
	}

	if summary.TotalDone != 2 || summary.TotalNotDone != 1 || summary.Total != 3 {
		t.Errorf("unexpected counts: done=%d notDone=%d total=%d",
			summary.TotalDone, summary.TotalNotDone, summary.Total)
	}
}

func TestFetchSummary_MissingRemoteURL(t *testing.T) {
	client := NewClient("")
	_, err := client.FetchSummary(context.Background())
	if !errors.Is(err, ErrMissingRemoteURL) {
		t.Fatalf("expected ErrMissingRemoteURL, got %v", err)
	}
}

func TestFetchSummary_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := NewClient(srv.URL)
	_, err := client.FetchSummary(context.Background())
	if err == nil {
		t.Fatal("expected error for 500 status, got nil")
	}
}

func TestWidget_RenderSummaryAndError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"todo_lists":[{"id": 1, "title": "Inbox", "body": "- [x] done\n- [ ] todo 1\n- [ ] todo 2"}]}`))
	}))
	defer srv.Close()

	w := NewWidget(&Settings{RemoteURL: srv.URL})
	out := w.Content(context.Background())
	expectedHeader := " [yellow]Total:[white] [green]1[white]/[yellow]2[white] (3)\n"
	expectedRow := " [aqua]Inbox[white]: ([yellow]1[white]/[green]3[white])\n"
	if !strings.Contains(out, expectedHeader) || !strings.Contains(out, expectedRow) {
		t.Errorf("unexpected widget output: %q", out)
	}

	// Verify color coding for 0 done (gray), partial (yellow), and all done (green).
	rendered := RenderSummary(&Summary{
		TotalDone:    4,
		TotalNotDone: 16,
		Total:        20,
		Lists: []TodoList{
			{ID: 1, Title: "Inbox", DoneCount: 0, TotalCount: 7},
			{ID: 2, Title: "Optimizations", DoneCount: 1, TotalCount: 10},
			{ID: 3, Title: "DoneList", DoneCount: 3, TotalCount: 3},
		},
	})
	for _, want := range []string{
		" [yellow]Total:[white] [green]4[white]/[yellow]16[white] (20)\n",
		" [aqua]Inbox[white]: ([gray]0[white]/[green]7[white])\n",
		" [aqua]Optimizations[white]: ([yellow]1[white]/[green]10[white])\n",
		" [aqua]DoneList[white]: ([green]3[white]/[green]3[white])\n",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("RenderSummary missing %q in:\n%s", want, rendered)
		}
	}

	errWidget := NewWidget(&Settings{RemoteURL: ""})
	errOut := errWidget.Content(context.Background())
	if !strings.Contains(errOut, "DOER_REMOTE_URL is not set") {
		t.Errorf("unexpected error output: %q", errOut)
	}
}

func BenchmarkCountMarkdownCheckboxes(b *testing.B) {
	body := strings.Repeat("- [x] completed task\n- [ ] pending task\n* [X] another done\n  - [ ] indented\nplain text line\n", 20)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		countMarkdownCheckboxes(body)
	}
}

func BenchmarkRenderSummary(b *testing.B) {
	lists := make([]TodoList, 20)
	for i := range lists {
		lists[i] = TodoList{
			ID:    i + 1,
			Title: "Project List",
			Body:  strings.Repeat("- [x] done\n- [ ] todo\n", 10),
		}
	}
	summary := &Summary{
		TotalDone:    200,
		TotalNotDone: 200,
		Total:        400,
		Lists:        lists,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = RenderSummary(summary)
	}
}

func BenchmarkFetchSummary(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"todo_lists":[
			{"id": 1, "title": "Inbox", "done_count": 3, "total_count": 18},
			{"id": 2, "title": "Sprint", "body": "- [x] done\n- [ ] todo 1\n- [ ] todo 2"}
		]}`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL)
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := client.FetchSummary(ctx); err != nil {
			b.Fatal(err)
		}
	}
}
