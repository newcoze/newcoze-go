package newcoze

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// List lists knowledge datasets in the API key's workspace (GET /v1/datasets).
func (r *datasets) List(ctx context.Context, req *ListDatasetsReq) (NumberPaged[Dataset], error) {
	if req == nil {
		req = &ListDatasetsReq{}
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	if req.PageNum == 0 {
		req.PageNum = 1
	}
	return NewNumberPaged(
		func(request *pageRequest) (*pageResponse[Dataset], error) {
			response := new(listDatasetsResp)
			err := r.client.rawRequest(ctx, &RawRequestReq{
				Method: http.MethodGet,
				URL:    "/v1/datasets",
				Body:   req.toReq(request),
			}, response)
			if err != nil {
				return nil, err
			}
			var items []*Dataset
			var total int
			if response.Data != nil {
				items = response.Data.DatasetList
				total = response.Data.TotalCount
			}
			return &pageResponse[Dataset]{
				response: response.HTTPResponse,
				Total:    total,
				HasMore:  len(items) >= request.PageSize,
				Data:     items,
				LogID:    response.HTTPResponse.LogID(),
			}, nil
		}, req.PageSize, req.PageNum)
}

// Retrieve performs RAG retrieval across one or more knowledge datasets (POST /v1/datasets/retrieve).
func (r *datasets) Retrieve(ctx context.Context, req *RetrieveDatasetsReq) (*RetrieveDatasetsResp, error) {
	if req == nil || len(req.Datasets) == 0 {
		return nil, errors.New("newcoze: RetrieveDatasetsReq.datasets is required (dataset_ids is removed)")
	}
	for _, d := range req.Datasets {
		if d == nil || strings.TrimSpace(d.DatasetID) == "" {
			return nil, errors.New("newcoze: each datasets[] item must have non-empty dataset_id")
		}
		if d.Version == "draft" {
			return nil, errors.New("newcoze: version 'draft' is not allowed in OpenAPI retrieve")
		}
	}
	request := &RawRequestReq{
		Method: http.MethodPost,
		URL:    "/v1/datasets/retrieve",
		Body:   req,
	}
	response := new(retrieveDatasetsResp)
	err := r.client.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	if response.Data == nil {
		response.Data = &RetrieveDatasetsResp{}
	}
	response.Data.setHTTPResponse(response.HTTPResponse)
	return response.Data, nil
}

// ListVersions lists active released versions of a dataset (GET /v1/datasets/:dataset_id/versions).
func (r *datasets) ListVersions(ctx context.Context, req *ListDatasetVersionsReq) (*ListDatasetVersionsResp, error) {
	if req == nil || req.DatasetID == "" || strings.Trim(req.DatasetID, "0123456789") != "" {
		return nil, errors.New("newcoze: ListDatasetVersionsReq.dataset_id must be a numeric string")
	}
	if req.PageNum <= 0 {
		req.PageNum = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	response := new(listDatasetVersionsResp)
	err := r.client.rawRequest(ctx, &RawRequestReq{
		Method: http.MethodGet,
		URL:    "/v1/datasets/" + url.PathEscape(req.DatasetID) + "/versions",
		Body:   req,
	}, response)
	if err != nil {
		return nil, err
	}
	if response.Data == nil {
		response.Data = &ListDatasetVersionsResp{}
	}
	response.Data.setHTTPResponse(response.HTTPResponse)
	return response.Data, nil
}

type SearchType string

const (
	SearchTypeSemantic SearchType = "semantic"
	SearchTypeFullText SearchType = "full_text"
	SearchTypeHybrid   SearchType = "hybrid"
)

type Dataset struct {
	DatasetID       string `json:"dataset_id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	IconURI         string `json:"icon_uri"`
	LatestVersion   string `json:"latest_version"`
	LatestReleaseID string `json:"latest_release_id"`
	DocCount        int    `json:"doc_count"`
	SliceCount      int    `json:"slice_count"`
}

type ListDatasetsReq struct {
	Name     string `query:"name,omitempty" json:"-"`
	PageNum  int    `query:"page_num" json:"-"`
	PageSize int    `query:"page_size" json:"-"`
}

type ListDatasetsResp struct {
	baseModel
	TotalCount  int        `json:"total_count"`
	DatasetList []*Dataset `json:"dataset_list"`
}

type DatasetRef struct {
	DatasetID string `json:"dataset_id"`
	Version   string `json:"version,omitempty"` // "latest" 或 "vX.Y.Z"；空按 "latest" 处理，绝不传 "draft"
}

type RetrieveDatasetsReq struct {
	Datasets     []*DatasetRef `json:"datasets"`
	Query        string        `json:"query"`
	SearchType   SearchType    `json:"search_type,omitempty"`
	TopK         *int          `json:"top_k,omitempty"`
	MinScore     *float64      `json:"min_score,omitempty"`
	EnableRerank bool          `json:"enable_rerank,omitempty"`
}

type RetrievedChunk struct {
	SliceID        string            `json:"slice_id"`
	DocumentID     string            `json:"document_id"`
	DocumentName   string            `json:"document_name"`
	DatasetID      string            `json:"dataset_id"`
	Content        string            `json:"content"`
	ContextContent string            `json:"context_content"`
	Score          float64           `json:"score"`
	Version        string            `json:"version"`
	ReleaseID      string            `json:"release_id"`
	ManifestHash   string            `json:"manifest_hash"`
	Extra          map[string]string `json:"extra,omitempty"`
}

type ResolvedDataset struct {
	DatasetID    string `json:"dataset_id"`
	Version      string `json:"version"`
	ReleaseID    string `json:"release_id"`
	ManifestHash string `json:"manifest_hash"`
}

type RetrieveDatasetsResp struct {
	baseModel
	Chunks   []*RetrievedChunk  `json:"chunks"`
	Resolved []*ResolvedDataset `json:"resolved"`
}

type DatasetVersion struct {
	DatasetID    string `json:"dataset_id"`
	Version      string `json:"version"`
	ReleaseID    string `json:"release_id"`
	DocCount     int    `json:"doc_count"`
	SliceCount   int    `json:"slice_count"`
	ManifestHash string `json:"manifest_hash"`
	PublishedAt  int64  `json:"published_at"`
}

type ListDatasetVersionsReq struct {
	DatasetID string `json:"-"` // 必填，纯数字字符串（会放进 URL path）
	PageNum   int    `query:"page_num" json:"-"`
	PageSize  int    `query:"page_size" json:"-"`
}

type ListDatasetVersionsResp struct {
	baseModel
	Versions   []*DatasetVersion `json:"versions"`
	TotalCount int               `json:"total_count"`
}

type listDatasetsResp struct {
	baseResponse
	Data *ListDatasetsResp `json:"data"`
}

type retrieveDatasetsResp struct {
	baseResponse
	Data *RetrieveDatasetsResp `json:"data"`
}

type listDatasetVersionsResp struct {
	baseResponse
	Data *ListDatasetVersionsResp `json:"data"`
}

func (r ListDatasetsReq) toReq(request *pageRequest) *ListDatasetsReq {
	return &ListDatasetsReq{
		Name:     r.Name,
		PageNum:  request.PageNum,
		PageSize: request.PageSize,
	}
}

type datasets struct {
	client *core
}

func newDatasets(core *core) *datasets {
	return &datasets{
		client: core,
	}
}
