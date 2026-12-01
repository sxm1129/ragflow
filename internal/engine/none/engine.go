// Package none is a process-local document store. It does not open a network
// connection and it does not rank chunks.
package none

import (
	"context"

	"gorm.io/gorm"

	"ragflow/internal/engine/types"
)

const EngineType = "none"

type Engine struct{}

func New() *Engine { return &Engine{} }

func (e *Engine) GetType() string { return EngineType }

func (e *Engine) Ping(context.Context) error { return nil }

func (e *Engine) Close() error { return nil }

func (e *Engine) SupportsPageRank() bool { return false }

func (e *Engine) CreateChunkStore(context.Context, string, string, int, string, string) error {
	return nil
}

func (e *Engine) InsertChunks(context.Context, []map[string]interface{}, string, string, string) ([]string, error) {
	return nil, nil
}

func (e *Engine) UpdateChunks(context.Context, map[string]interface{}, map[string]interface{}, string, string) error {
	return nil
}

func (e *Engine) DeleteChunks(context.Context, map[string]interface{}, string, string) (int64, error) {
	return 0, nil
}

func (e *Engine) Search(context.Context, *types.SearchRequest) (*types.SearchResult, error) {
	return &types.SearchResult{Chunks: []map[string]interface{}{}, Total: 0}, nil
}

func (e *Engine) GetChunk(context.Context, string, string, []string) (interface{}, error) {
	return nil, nil
}

func (e *Engine) DropChunkStore(context.Context, string, string) error { return nil }

func (e *Engine) ChunkStoreExists(context.Context, string, string) (bool, error) {
	return false, nil
}

func (e *Engine) CreateMetadataStore(context.Context, string) error { return nil }

func (e *Engine) InsertMetadata(context.Context, []map[string]interface{}, string) ([]string, error) {
	return nil, nil
}

func (e *Engine) UpdateMetadata(context.Context, string, string, map[string]interface{}, string) error {
	return nil
}

func (e *Engine) DeleteMetadata(context.Context, map[string]interface{}, string) (int64, error) {
	return 0, nil
}

func (e *Engine) DeleteMetadataKeys(context.Context, string, string, []string, string) error {
	return nil
}

func (e *Engine) DropMetadataStore(context.Context, string) error { return nil }

func (e *Engine) MetadataStoreExists(context.Context, string) (bool, error) {
	return false, nil
}

func (e *Engine) SearchMetadata(context.Context, *types.SearchMetadataRequest) (*types.SearchMetadataResult, error) {
	return &types.SearchMetadataResult{MetadataRecords: []map[string]interface{}{}, Total: 0}, nil
}

func (e *Engine) IndexDocument(context.Context, string, string, interface{}) error { return nil }

func (e *Engine) DeleteDocument(context.Context, string, string) error { return nil }

func (e *Engine) BulkIndex(context.Context, string, []interface{}) (interface{}, error) {
	return nil, nil
}

func (e *Engine) GetFields(chunks []map[string]interface{}, fields []string) map[string]map[string]interface{} {
	return map[string]map[string]interface{}{}
}

func (e *Engine) GetAggregation([]map[string]interface{}, string) []map[string]interface{} {
	return []map[string]interface{}{}
}

func (e *Engine) GetHighlight([]map[string]interface{}, []string, string) map[string]string {
	return map[string]string{}
}

func (e *Engine) RunSQL(context.Context, string, string) ([]map[string]interface{}, error) {
	return []map[string]interface{}{}, nil
}

func (e *Engine) GetChunkIDs([]map[string]interface{}) []string { return nil }

func (e *Engine) KNNScores(context.Context, []map[string]interface{}, []float64, int) (map[string]interface{}, error) {
	return map[string]interface{}{}, nil
}

func (e *Engine) GetScores(map[string]interface{}) map[string]float64 {
	return map[string]float64{}
}

func (e *Engine) FilterDocIdsByMetaPushdown(context.Context, *gorm.DB, []string, []map[string]interface{}, string) []string {
	return nil
}
