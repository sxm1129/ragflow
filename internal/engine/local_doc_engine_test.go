package engine

import (
	"context"
	"testing"

	"ragflow/internal/engine/none"
	"ragflow/internal/engine/types"
)

var _ DocEngine = none.New()

func TestInitLocalDocEngineDoesNotUseRemoteEngine(t *testing.T) {
	if err := InitLocalDocEngine(); err != nil {
		t.Fatal(err)
	}
	if got := GetEngineType(); got != none.EngineType {
		t.Fatalf("engine type = %q, want %q", got, none.EngineType)
	}
	if Get().GetType() != none.EngineType {
		t.Fatalf("installed engine type = %q", Get().GetType())
	}
	result, err := Get().Search(context.Background(), &types.SearchRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.Total != 0 || len(result.Chunks) != 0 {
		t.Fatalf("search = %#v, want empty", result)
	}
}
