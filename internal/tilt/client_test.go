package tilt

import "testing"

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
