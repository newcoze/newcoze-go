package newcoze

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDatasets(t *testing.T) {
	t.Run("list datasets GET /v1/datasets", func(t *testing.T) {
		ds := newDatasets(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/v1/datasets", req.URL.Path)
			assert.Equal(t, "FAQ", req.URL.Query().Get("name"))
			assert.Equal(t, "0", req.URL.Query().Get("format_type"))
			assert.Empty(t, req.URL.Query().Get("space_id"))

			return mockResponse(http.StatusOK, &listDatasetsResp{
				Data: &ListDatasetsResp{
					TotalCount: 1,
					DatasetList: []*Dataset{
						{
							DatasetID:  "ds-1",
							Name:       "FAQ",
							FormatType: DatasetFormatTypeText,
							Status:     DatasetStatusEnabled,
							DocCount:   3,
							SliceCount: 42,
						},
					},
				},
			})
		})))

		pager, err := ds.List(context.Background(), &ListDatasetsReq{
			Name:       "FAQ",
			FormatType: ptr(DatasetFormatTypeText),
		})
		require.NoError(t, err)
		assert.Equal(t, 1, pager.Total())
		require.Len(t, pager.Items(), 1)
		assert.Equal(t, "ds-1", pager.Items()[0].DatasetID)
	})

	t.Run("retrieve datasets POST /v1/datasets/retrieve", func(t *testing.T) {
		ds := newDatasets(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/datasets/retrieve", req.URL.Path)

			raw, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			var payload map[string]any
			require.NoError(t, json.Unmarshal(raw, &payload))
			assert.Equal(t, "hybrid", payload["search_type"])
			assert.Equal(t, true, payload["enable_rerank"])

			return mockResponse(http.StatusOK, &retrieveDatasetsResp{
				Data: &RetrieveDatasetsResp{
					Chunks: []*RetrievedChunk{
						{
							SliceID:      "slice-1",
							DocumentID:   "doc-1",
							DocumentName: "guide.md",
							DatasetID:    "ds-1",
							Content:      "Use POST /v1/workflows/chat",
							Score:        0.91,
						},
					},
				},
			})
		})))

		resp, err := ds.Retrieve(context.Background(), &RetrieveDatasetsReq{
			DatasetIDs:   []string{"ds-1"},
			Query:        "how to chat",
			SearchType:   SearchTypeHybrid,
			TopK:         ptr(5),
			MinScore:     ptr(0.5),
			EnableRerank: true,
		})
		require.NoError(t, err)
		require.Len(t, resp.Chunks, 1)
		assert.Equal(t, "slice-1", resp.Chunks[0].SliceID)
		assert.InDelta(t, 0.91, resp.Chunks[0].Score, 1e-6)
	})
}
