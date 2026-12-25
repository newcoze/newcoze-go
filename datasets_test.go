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
			assert.Equal(t, "", req.URL.Query().Get("format_type"))
			assert.Empty(t, req.URL.Query().Get("space_id"))

			return mockResponse(http.StatusOK, &listDatasetsResp{
				Data: &ListDatasetsResp{
					TotalCount: 1,
					DatasetList: []*Dataset{
						{
							DatasetID:       "1000001",
							Name:            "FAQ",
							Description:     "faq desc",
							IconURI:         "",
							LatestVersion:   "v1.0.2",
							LatestReleaseID: "8001",
							DocCount:        3,
							SliceCount:      42,
						},
					},
				},
			})
		})))

		pager, err := ds.List(context.Background(), &ListDatasetsReq{Name: "FAQ"})
		require.NoError(t, err)
		assert.Equal(t, 1, pager.Total())
		require.Len(t, pager.Items(), 1)
		assert.Equal(t, "1000001", pager.Items()[0].DatasetID)
		assert.Equal(t, "v1.0.2", pager.Items()[0].LatestVersion)
		assert.Equal(t, "8001", pager.Items()[0].LatestReleaseID)
	})

	t.Run("retrieve datasets POST /v1/datasets/retrieve", func(t *testing.T) {
		calls := 0
		ds := newDatasets(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/datasets/retrieve", req.URL.Path)

			raw, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			rawStr := string(raw)
			assert.Contains(t, rawStr, `"datasets":[{"dataset_id":"1000001","version":"v1.0.0"}]`)
			assert.NotContains(t, rawStr, "dataset_ids")
			var payload map[string]any
			require.NoError(t, json.Unmarshal(raw, &payload))
			assert.Equal(t, "hybrid", payload["search_type"])

			return mockResponse(http.StatusOK, &retrieveDatasetsResp{
				Data: &RetrieveDatasetsResp{
					Chunks: []*RetrievedChunk{
						{
							SliceID:        "slice-1",
							DocumentID:     "doc-1",
							DocumentName:   "guide.md",
							DatasetID:      "1000001",
							Content:        "Use POST /v1/workflows/chat",
							ContextContent: "prev\nUse POST /v1/workflows/chat\nnext",
							Score:          0.91,
							Version:        "v1.0.0",
							ReleaseID:      "8001",
							ManifestHash:   "mh-1",
							Extra:          map[string]string{"block_type": "text"},
						},
					},
					Resolved: []*ResolvedDataset{
						{DatasetID: "1000001", Version: "v1.0.0", ReleaseID: "8001", ManifestHash: "mh-1"},
					},
				},
			})
		})))

		resp, err := ds.Retrieve(context.Background(), &RetrieveDatasetsReq{
			Datasets:     []*DatasetRef{{DatasetID: "1000001", Version: "v1.0.0"}},
			Query:        "how to chat",
			SearchType:   SearchTypeHybrid,
			EnableRerank: false,
		})
		require.NoError(t, err)
		require.Len(t, resp.Chunks, 1)
		assert.Equal(t, "slice-1", resp.Chunks[0].SliceID)
		assert.Equal(t, "v1.0.0", resp.Chunks[0].Version)
		assert.Equal(t, "mh-1", resp.Chunks[0].ManifestHash)
		require.Len(t, resp.Resolved, 1)
		assert.Equal(t, "8001", resp.Resolved[0].ReleaseID)

		// Local validation: empty Datasets must fail without sending HTTP request.
		_, err = ds.Retrieve(context.Background(), &RetrieveDatasetsReq{Query: "q"})
		require.Error(t, err)
		// Version 'draft' rejected locally.
		_, err = ds.Retrieve(context.Background(), &RetrieveDatasetsReq{
			Datasets: []*DatasetRef{{DatasetID: "1000001", Version: "draft"}},
			Query:    "q",
		})
		require.Error(t, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("retrieve omits empty version key", func(t *testing.T) {
		ds := newDatasets(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			raw, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			var payload map[string]any
			require.NoError(t, json.Unmarshal(raw, &payload))
			datasetsArr, ok := payload["datasets"].([]any)
			require.True(t, ok)
			require.Len(t, datasetsArr, 1)
			item, ok := datasetsArr[0].(map[string]any)
			require.True(t, ok)
			_, hasVersion := item["version"]
			assert.False(t, hasVersion)
			return mockResponse(http.StatusOK, &retrieveDatasetsResp{Data: &RetrieveDatasetsResp{}})
		})))
		_, err := ds.Retrieve(context.Background(), &RetrieveDatasetsReq{
			Datasets: []*DatasetRef{{DatasetID: "1000001"}},
			Query:    "q",
		})
		require.NoError(t, err)
	})

	t.Run("list versions GET /v1/datasets/:id/versions", func(t *testing.T) {
		calls := 0
		ds := newDatasets(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/v1/datasets/1000001/versions", req.URL.Path)
			assert.Equal(t, "1", req.URL.Query().Get("page_num"))
			assert.Equal(t, "20", req.URL.Query().Get("page_size"))
			return mockResponse(http.StatusOK, &listDatasetVersionsResp{
				Data: &ListDatasetVersionsResp{
					TotalCount: 1,
					Versions: []*DatasetVersion{
						{
							DatasetID:    "1000001",
							Version:      "v1.0.0",
							ReleaseID:    "8001",
							DocCount:     2,
							SliceCount:   10,
							ManifestHash: "mh-abc",
							PublishedAt:  1766400000000,
						},
					},
				},
			})
		})))

		resp, err := ds.ListVersions(context.Background(), &ListDatasetVersionsReq{DatasetID: "1000001"})
		require.NoError(t, err)
		assert.Equal(t, 1, resp.TotalCount)
		require.Len(t, resp.Versions, 1)
		assert.Equal(t, "v1.0.0", resp.Versions[0].Version)
		assert.Equal(t, "mh-abc", resp.Versions[0].ManifestHash)
		assert.EqualValues(t, 1766400000000, resp.Versions[0].PublishedAt)

		_, err = ds.ListVersions(context.Background(), &ListDatasetVersionsReq{DatasetID: "abc/123"})
		require.Error(t, err)
		assert.Equal(t, 1, calls)
	})
}
