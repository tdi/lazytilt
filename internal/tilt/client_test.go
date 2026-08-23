package tilt

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResourceTypeFromSpecs(t *testing.T) {
	cases := []struct {
		name string
		r    apiResource
		want string
	}{
		{
			name: "tiltfile by name",
			r:    apiResource{Metadata: apiMetadata{Name: "(Tiltfile)"}},
			want: "tiltfile",
		},
		{
			name: "parenthesized name",
			r:    apiResource{Metadata: apiMetadata{Name: "(uncategorized)"}},
			want: "tiltfile",
		},
		{
			name: "k8s spec",
			r: apiResource{
				Metadata: apiMetadata{Name: "api"},
				Status:   apiResStatus{Specs: []apiSpec{{Type: "k8s"}}},
			},
			want: "k8s",
		},
		{
			name: "local spec",
			r: apiResource{
				Metadata: apiMetadata{Name: "lint"},
				Status:   apiResStatus{Specs: []apiSpec{{Type: "local"}}},
			},
			want: "local",
		},
		{
			name: "docker-compose spec",
			r: apiResource{
				Metadata: apiMetadata{Name: "web"},
				Status:   apiResStatus{Specs: []apiSpec{{Type: "docker-compose"}}},
			},
			want: "dc",
		},
		{
			name: "fallback to k8s via podName",
			r: apiResource{
				Metadata: apiMetadata{Name: "api"},
				Status:   apiResStatus{K8sResourceInfo: &apiK8sInfo{PodName: "api-xyz"}},
			},
			want: "k8s",
		},
		{
			name: "default local",
			r:    apiResource{Metadata: apiMetadata{Name: "misc"}},
			want: "local",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resourceTypeFromSpecs(tc.r); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSpanName(t *testing.T) {
	l := &apiLogList{
		Spans: map[string]apiLogSpan{
			"build:1": {ManifestName: "postgres"},
			"empty":   {ManifestName: ""},
		},
	}
	cases := []struct {
		id, want string
	}{
		{"build:1", "postgres"},
		{"empty", ""},
		{"missing", "_global"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			if got := l.spanName(tc.id); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDiscoverToken(t *testing.T) {
	cases := []struct {
		name string
		env  string
		file string
		want string
	}{
		{"env wins", "  from-env  ", "from-file\n", "from-env"},
		{"file fallback", "", "from-file\n", "from-file"},
		{"neither set", "", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.file != "" {
				if err := os.WriteFile(filepath.Join(dir, "token"), []byte(tc.file), 0600); err != nil {
					t.Fatalf("writing token file: %v", err)
				}
			}
			t.Setenv("TILT_TOKEN", tc.env)
			t.Setenv("TILT_DEV_DIR", dir)

			if got := discoverToken(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTokenHeader(t *testing.T) {
	cases := []struct {
		name  string
		token string
		want  string
	}{
		{"token sent", "abc123", "abc123"},
		{"no token, no header", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TILT_TOKEN", "")
			t.Setenv("TILT_DEV_DIR", t.TempDir())

			var got string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("X-Tilt-Token")
				w.Write([]byte(`{"uiSession":{},"uiResources":[],"logList":{}}`))
			}))
			defer srv.Close()

			c := NewClient(strings.TrimPrefix(srv.URL, "http://"), tc.token)
			if _, _, _, err := c.FetchAll(context.Background()); err != nil {
				t.Fatalf("FetchAll: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
