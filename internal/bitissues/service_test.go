package bitissues_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/bit-issues/cli/internal/bitissues"
	clientgo "github.com/bit-issues/client-go"
)

func TestListProjectsClampsAndForwardsFilters(t *testing.T) {
	t.Parallel()

	var gotLimit, gotOffset, gotSearch string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotLimit = r.URL.Query().Get("limit")
		gotOffset = r.URL.Query().Get("offset")
		gotSearch = r.URL.Query().Get("search")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":"demo","name":"Demo"}],"total":1}`))
	}))
	defer backend.Close()

	page, err := newService(t, backend).ListProjects(t.Context(), "  demo  ", 0, -5)
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	// Offset 0 renders offset=0 through the embedded pagination path; the
	// server-side default is also 0, so the page is identical.
	if gotLimit != "20" || gotOffset != "0" || gotSearch != "demo" {
		t.Errorf("query = limit %q offset %q search %q, want 20/0/demo", gotLimit, gotOffset, gotSearch)
	}
	if page.Total != 1 || page.Limit != 20 || page.Offset != 0 || len(page.Items) != 1 {
		t.Errorf("page = %+v, want one item with clamped paging", page)
	}
}

func TestEnsureProject(t *testing.T) {
	t.Parallel()

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"demo","name":"Demo"}`))
	}))
	t.Cleanup(backend.Close)

	svc := newService(t, backend)

	t.Run("empty slug", func(t *testing.T) {
		t.Parallel()

		if err := svc.EnsureProject(t.Context(), ""); err != nil {
			t.Errorf("EnsureProject error = %v, want nil", err)
		}
	})

	t.Run("existing project", func(t *testing.T) {
		t.Parallel()

		if err := svc.EnsureProject(t.Context(), "demo"); err != nil {
			t.Errorf("EnsureProject error = %v, want nil", err)
		}
	})
}

func TestEnsureProjectMissing(t *testing.T) {
	t.Parallel()

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer backend.Close()

	if err := newService(t, backend).EnsureProject(t.Context(), "missing"); err == nil {
		t.Error("EnsureProject error = nil, want error for missing project")
	}
}

func TestListProjectsCapsOffset(t *testing.T) {
	t.Parallel()

	var gotOffset string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotOffset = r.URL.Query().Get("offset")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"total":0}`))
	}))
	defer backend.Close()

	page, err := newService(t, backend).ListProjects(t.Context(), "", 0, bitissues.MaxOffsetForTest+1)
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	if want := strconv.Itoa(
		bitissues.MaxOffsetForTest,
	); gotOffset != want ||
		page.Offset != bitissues.MaxOffsetForTest {
		t.Errorf("offset = query %q page %d, want %q/%d", gotOffset, page.Offset, want, bitissues.MaxOffsetForTest)
	}
}

func TestListTasksRejectsInvalidFilters(t *testing.T) {
	t.Parallel()

	svc := newService(t, httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})))

	tests := []struct {
		name  string
		query bitissues.TaskQuery
		want  error
	}{
		{
			name:  "status enum",
			query: bitissues.TaskQuery{Statuses: []string{"bogus"}},
			want:  bitissues.ErrInvalidStatus,
		},
		{
			name:  "priority enum",
			query: bitissues.TaskQuery{Priorities: []string{"bogus"}},
			want:  bitissues.ErrInvalidPriority,
		},
		{name: "empty search", query: bitissues.TaskQuery{Search: "++"}, want: bitissues.ErrEmptySearch},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := svc.ListTasks(t.Context(), tt.query); !errors.Is(err, tt.want) {
				t.Errorf("ListTasks error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestListTasksQueryRendering(t *testing.T) {
	t.Parallel()

	unassigned := int64(0)
	assigneeID := int64(3)

	tests := []struct {
		name       string
		query      bitissues.TaskQuery
		want       map[string]string
		wantAbsent []string
	}{
		{
			// Regression: assignee=0 (unassigned) must survive the reused
			// client-go ToQuery path. Offset 0 renders offset=0 through the
			// embedded PaginationOptions path (server default is also 0).
			name:  "assignee zero renders assignee=0",
			query: bitissues.TaskQuery{Assignee: &unassigned},
			want: map[string]string{
				"assignee": "0",
				"limit":    "20",
				"offset":   "0",
				"sort":     "-created_at",
			},
			wantAbsent: []string{"statuses", "priorities", "search", "author", "project"},
		},
		{
			// Behavior evidence for the embedded path: a clamped offset of 0
			// is rendered as offset=0 rather than omitted.
			name:  "explicit zero offset renders offset=0",
			query: bitissues.TaskQuery{Offset: 0},
			want: map[string]string{
				"limit":  "20",
				"offset": "0",
				"sort":   "-created_at",
			},
			wantAbsent: []string{"assignee", "statuses", "priorities", "search", "author", "project"},
		},
		{
			name:       "nil assignee omits the parameter",
			query:      bitissues.TaskQuery{},
			wantAbsent: []string{"assignee"},
		},
		{
			name: "assignee positive renders the user id",
			query: bitissues.TaskQuery{
				Assignee: &assigneeID,
			},
			want: map[string]string{"assignee": "3"},
		},
		{
			name: "statuses and priorities render as CSV",
			query: bitissues.TaskQuery{
				Statuses:   []string{"New", "In Progress"},
				Priorities: []string{"Minor", "Critical"},
			},
			want: map[string]string{
				"statuses":   "New,In Progress",
				"priorities": "Minor,Critical",
			},
		},
		{
			name:  "invalid sort normalizes to newest first",
			query: bitissues.TaskQuery{Sort: "bogus"},
			want:  map[string]string{"sort": "-created_at"},
		},
		{
			name:  "valid sort passes through",
			query: bitissues.TaskQuery{Sort: "created_at"},
			want:  map[string]string{"sort": "created_at"},
		},
		{
			name:  "search is sanitized before rendering",
			query: bitissues.TaskQuery{Search: " ++login++ "},
			want:  map[string]string{"search": "login"},
		},
		{
			name: "clamped paging renders when set",
			query: bitissues.TaskQuery{
				Limit:  50,
				Offset: 40,
			},
			want: map[string]string{"limit": "50", "offset": "40"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got url.Values
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.URL.Query()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"items":[],"total":0}`))
			}))
			defer backend.Close()

			if _, err := newService(t, backend).ListTasks(t.Context(), tt.query); err != nil {
				t.Fatalf("ListTasks: %v", err)
			}

			for key, want := range tt.want {
				if v := got.Get(key); v != want {
					t.Errorf("query[%q] = %q, want %q", key, v, want)
				}
			}
			for _, key := range tt.wantAbsent {
				if _, ok := got[key]; ok {
					t.Errorf("query[%q] = %q, want the parameter absent", key, got.Get(key))
				}
			}
		})
	}
}

func TestGetCommentNotFound(t *testing.T) {
	t.Parallel()

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"comments":[{"id":7,"content":"hi"}]}`))
	}))
	defer backend.Close()

	if _, err := newService(t, backend).GetComment(t.Context(), 1, 99); !errors.Is(err, bitissues.ErrCommentNotFound) {
		t.Errorf("GetComment error = %v, want ErrCommentNotFound", err)
	}
}

func TestListTasksValidationPrecedence(t *testing.T) {
	t.Parallel()

	svc := newService(t, httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})))

	// Validation order is statuses, then priorities, then the search check;
	// an invalid status must win over both.
	_, err := svc.ListTasks(t.Context(), bitissues.TaskQuery{
		Statuses:   []string{"bogus"},
		Priorities: []string{"bogus"},
		Search:     "++",
	})
	if !errors.Is(err, bitissues.ErrInvalidStatus) {
		t.Fatalf("ListTasks error = %v, want ErrInvalidStatus", err)
	}
	if errors.Is(err, bitissues.ErrInvalidPriority) || errors.Is(err, bitissues.ErrEmptySearch) {
		t.Errorf("ListTasks error = %v, want the status error to win", err)
	}
}

func newService(t *testing.T, backend *httptest.Server) *bitissues.Service {
	t.Helper()

	session, err := clientgo.NewSession(
		backend.URL+"/api/v1",
		clientgo.Tokens{},
		clientgo.WithHTTPClient(backend.Client()),
	)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}

	return bitissues.New(session)
}
