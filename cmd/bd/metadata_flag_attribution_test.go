package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestMergeProjectAttribution(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		metadata  string
		projectID string
		want      string
	}{
		{"adds declared identity", `{}`, "org/project", `{"aihub_project_id":"org/project"}`},
		{"preserves explicit identity", `{"aihub_project_id":"other/project"}`, "org/project", `{"aihub_project_id":"other/project"}`},
		{"keeps unrelated keys", `{"priority":"P1"}`, "org/project", `{"priority":"P1","aihub_project_id":"org/project"}`},
		{"no declared identity is a no-op", `{"priority":"P1"}`, "", `{"priority":"P1"}`},
		{"invalid metadata is returned unchanged", `[]`, "org/project", `[]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := mergeProjectAttribution(json.RawMessage(tc.metadata), tc.projectID)
			var gotValue, wantValue any
			if err := json.Unmarshal(got, &gotValue); err != nil {
				t.Fatalf("decode got: %v", err)
			}
			if err := json.Unmarshal([]byte(tc.want), &wantValue); err != nil {
				t.Fatalf("decode want: %v", err)
			}
			if !reflect.DeepEqual(gotValue, wantValue) {
				t.Fatalf("mergeProjectAttribution(%s, %q) = %s, want %s", tc.metadata, tc.projectID, got, tc.want)
			}
		})
	}
}
