package newcoze_test

import (
	"reflect"
	"testing"

	newcoze "github.com/newcoze/newcoze-go"
)

// Compile-time verification from an external package: selectors must not be ambiguous.
func TestExternalRetrieveDatasetsRespSelectors(t *testing.T) {
	r := &newcoze.RetrieveDatasetsResp{}
	var _ string = r.LogID()
	var _ newcoze.HTTPResponse = r.Response()
	if got := r.LogID(); got != "" {
		t.Fatalf("expected empty logid on zero value, got %q", got)
	}

	// Ensure no exported response type has ambiguous promoted LogID/Response methods.
	resps := []any{
		&newcoze.RetrieveDatasetsResp{},
		&newcoze.ListDatasetsResp{},
		&newcoze.ListDatasetVersionsResp{},
		&newcoze.RunWorkflowsResp{},
		&newcoze.RetrieveWorkflowRunsHistoriesResp{},
		&newcoze.RetrieveWorkflowResp{},
		&newcoze.ClearChatContextResp{},
	}
	for _, v := range resps {
		typ := reflect.TypeOf(v)
		if _, ok := typ.MethodByName("LogID"); !ok {
			t.Fatalf("%s has missing or ambiguous LogID method", typ)
		}
		if _, ok := typ.MethodByName("Response"); !ok {
			t.Fatalf("%s has missing or ambiguous Response method", typ)
		}
	}
}
