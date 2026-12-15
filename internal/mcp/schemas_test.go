package mcp_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

const (
	maxToolNameLength = 64
	expectedToolCount = 6
)

func TestInferredInputSchemas(t *testing.T) {
	t.Parallel()

	schemas := inputSchemas(t)
	if len(schemas) != expectedToolCount {
		t.Fatalf("schema count = %d, want %d", len(schemas), expectedToolCount)
	}
	wantProperties := map[string][]string{
		"list_projects": {"search", "limit", "offset"},
		"get_project":   {"slug"},
		"list_tasks": {
			"project",
			"author",
			"assignee",
			"statuses",
			"priorities",
			"search",
			"sort",
			"limit",
			"offset",
		},
		"get_task":           {"id", "project", "number"},
		"list_task_comments": {"task_id", "limit", "offset"},
		"get_comment":        {"task_id", "comment_id"},
	}
	wantRequired := map[string][]string{
		"get_project":        {"slug"},
		"list_task_comments": {"task_id"},
		"get_comment":        {"task_id", "comment_id"},
	}

	for name, properties := range wantProperties {
		schema := schemas[name]
		if schema == nil {
			t.Fatalf("missing schema for %s", name)
		}
		if schema.Type != "object" {
			t.Errorf("%s root type = %q, want object", name, schema.Type)
		}
		if len(schema.Properties) != len(properties) {
			t.Errorf("%s property count = %d, want %d", name, len(schema.Properties), len(properties))
		}
		for _, property := range properties {
			field := schema.Properties[property]
			if field == nil {
				t.Errorf("%s is missing property %q", name, property)

				continue
			}
			if field.Description == "" {
				t.Errorf("%s.%s has no description", name, property)
			}
		}
		for property := range schema.Properties {
			if !slices.Contains(properties, property) {
				t.Errorf("%s has unexpected property %q", name, property)
			}
		}

		gotRequired := slices.Clone(schema.Required)
		wantReq := slices.Clone(wantRequired[name])
		slices.Sort(gotRequired)
		slices.Sort(wantReq)
		if !slices.Equal(gotRequired, wantReq) {
			t.Errorf("%s required = %v, want %v", name, gotRequired, wantReq)
		}
	}
}

func TestToolNamesWithinLimit(t *testing.T) {
	t.Parallel()

	for name := range inputSchemas(t) {
		if len(name) > maxToolNameLength {
			t.Errorf("tool name %q exceeds %d characters", name, maxToolNameLength)
		}
	}
}

func inputSchemas(t *testing.T) map[string]*jsonschema.Schema {
	t.Helper()

	session := testSession(t)
	tools := listTools(t, session, clientNameAlpha)
	schemas := make(map[string]*jsonschema.Schema, len(tools))
	for _, item := range tools {
		data, err := json.Marshal(item.InputSchema)
		if err != nil {
			t.Fatalf("%s input schema marshal: %v", item.Name, err)
		}

		var schema jsonschema.Schema
		if unmarshalErr := json.Unmarshal(data, &schema); unmarshalErr != nil {
			t.Fatalf("%s input schema unmarshal: %v", item.Name, unmarshalErr)
		}
		schemas[item.Name] = &schema
	}

	return schemas
}
