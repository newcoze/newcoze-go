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

	t.Run("retrieve datasets POST /v1/datasets/retrieval", func(t *testing.T) {
		calls := 0
		ds := newDatasets(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/v1/datasets/retrieval", req.URL.Path)

			raw, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			var payload map[string]any
			require.NoError(t, json.Unmarshal(raw, &payload))
			assert.Equal(t, "1000001", payload["knowledge_id"])
			assert.Equal(t, "v1.0.0", payload["version"])
			assert.Equal(t, "hybrid", payload["search_type"])
			rs, ok := payload["retrieval_setting"].(map[string]any)
			require.True(t, ok)
			assert.EqualValues(t, 5, rs["top_k"])

			return mockResponse(http.StatusOK, &RetrieveDatasetsResp{
				KnowledgeID:  "1000001",
				Version:      "v1.0.0",
				ReleaseID:    "8001",
				ManifestHash: "mh-1",
				Records: []*RetrievedRecord{
					{
						Title:   "guide.md",
						Content: "Use POST /v1/workflows/chat",
						Score:   0.91,
						Metadata: map[string]any{
							"slice_id":      "slice-1",
							"document_id":   "doc-1",
							"knowledge_id":  "1000001",
							"version":       "v1.0.0",
							"release_id":    "8001",
							"manifest_hash": "mh-1",
						},
					},
				},
			})
		})))

		topK := 5
		resp, err := ds.Retrieve(context.Background(), &RetrieveDatasetsReq{
			KnowledgeID:      "1000001",
			Version:          "v1.0.0",
			Query:            "how to chat",
			RetrievalSetting: &RetrievalSetting{TopK: &topK},
			SearchType:       SearchTypeHybrid,
			EnableRerank:     false,
		})
		require.NoError(t, err)
		require.Len(t, resp.Records, 1)
		assert.Equal(t, "guide.md", resp.Records[0].Title)
		assert.Equal(t, "v1.0.0", resp.Version)
		assert.Equal(t, "8001", resp.ReleaseID)
		assert.Equal(t, "mh-1", resp.ManifestHash)

		// Local validation: empty KnowledgeID must fail without sending HTTP request.
		_, err = ds.Retrieve(context.Background(), &RetrieveDatasetsReq{Query: "q"})
		require.Error(t, err)
		// Version 'draft' rejected locally.
		_, err = ds.Retrieve(context.Background(), &RetrieveDatasetsReq{
			KnowledgeID: "1000001",
			Version:     "draft",
			Query:       "q",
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
			_, hasVersion := payload["version"]
			assert.False(t, hasVersion)
			assert.Equal(t, "1000001", payload["knowledge_id"])
			return mockResponse(http.StatusOK, &RetrieveDatasetsResp{Records: []*RetrievedRecord{}})
		})))
		_, err := ds.Retrieve(context.Background(), &RetrieveDatasetsReq{
			KnowledgeID: "1000001",
			Query:       "q",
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

	t.Run("list datasets pagination uses has_more and total_count", func(t *testing.T) {
		ds := newDatasets(newCoreWithTransport(newMockTransport(func(req *http.Request) (*http.Response, error) {
			return mockResponse(http.StatusOK, &listDatasetsResp{
				Data: &ListDatasetsResp{
					TotalCount: 2,
					HasMore:    false,
					DatasetList: []*Dataset{
						{DatasetID: "1", Name: "d1"},
						{DatasetID: "2", Name: "d2"},
					},
				},
			})
		})))

		pager, err := ds.List(context.Background(), &ListDatasetsReq{PageNum: 1, PageSize: 2})
		require.NoError(t, err)
		assert.Equal(t, 2, pager.Total())
		assert.False(t, pager.HasMore())
	})
}
