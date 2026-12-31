package newcoze

import (
	"context"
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
			var hasMore bool
			if response.Data != nil {
				items = response.Data.DatasetList
				total = response.Data.TotalCount
				hasMore = response.Data.HasMore
			}
			if !hasMore && total > 0 {
				hasMore = request.PageNum*request.PageSize < total
			}
			return &pageResponse[Dataset]{
				response: response.HTTPResponse,
				Total:    total,
				HasMore:  hasMore,
				Data:     items,
				LogID:    response.HTTPResponse.LogID(),
			}, nil
		}, req.PageSize, req.PageNum)
}

// Retrieve performs Dify-compatible RAG retrieval with Newcoze release version pinning (POST /v1/datasets/retrieval).
func (r *datasets) Retrieve(ctx context.Context, req *RetrieveDatasetsReq) (*RetrieveDatasetsResp, error) {
	if req == nil || strings.TrimSpace(req.KnowledgeID) == "" {
		return nil, NewError(CodeInvalidParameter, "newcoze: RetrieveDatasetsReq.knowledge_id is required", "")
	}
	if strings.TrimSpace(req.Query) == "" {
		return nil, NewError(CodeInvalidParameter, "newcoze: RetrieveDatasetsReq.query is required", "")
	}
	if strings.TrimSpace(req.Version) == "draft" {
		return nil, NewError(CodeInvalidParameter, "newcoze: version 'draft' is not allowed in OpenAPI retrieval", "")
	}
	request := &RawRequestReq{
		Method: http.MethodPost,
		URL:    "/v1/datasets/retrieval",
		Body:   req,
	}
	response := new(RetrieveDatasetsResp)
	err := r.client.rawRequest(ctx, request, response)
	if err != nil {
		return nil, err
	}
	response.setHTTPResponse(response.HTTPResponse)
	return response, nil
}

// ListVersions lists active released versions of a dataset (GET /v1/datasets/:dataset_id/versions).
func (r *datasets) ListVersions(ctx context.Context, req *ListDatasetVersionsReq) (*ListDatasetVersionsResp, error) {
	if req == nil || req.DatasetID == "" || strings.Trim(req.DatasetID, "0123456789") != "" {
		return nil, NewError(CodeInvalidParameter, "newcoze: ListDatasetVersionsReq.dataset_id must be a numeric string", "")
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
	SourceType      int    `json:"source_type"`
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
	HasMore     bool       `json:"has_more"`
	DatasetList []*Dataset `json:"dataset_list"`
}

type RetrievalSetting struct {
	TopK           *int     `json:"top_k,omitempty"`
	ScoreThreshold *float64 `json:"score_threshold,omitempty"`
}

type RetrieveDatasetsReq struct {
	KnowledgeID      string            `json:"knowledge_id"`
	Version          string            `json:"version,omitempty"` // "latest", "vX.Y.Z", or "external"
	Query            string            `json:"query"`
	RetrievalSetting *RetrievalSetting `json:"retrieval_setting,omitempty"`
	SearchType       SearchType        `json:"search_type,omitempty"`
	EnableRerank     bool              `json:"enable_rerank,omitempty"`
}

type RetrievedRecord struct {
	Content  string         `json:"content"`
	Score    float64        `json:"score"`
	Title    string         `json:"title"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type RetrieveDatasetsResp struct {
	baseResponse
	baseModel
	Records      []*RetrievedRecord `json:"records"`
	KnowledgeID  string             `json:"knowledge_id"`
	Version      string             `json:"version"`
	ReleaseID    string             `json:"release_id,omitempty"`
	ManifestHash string             `json:"manifest_hash,omitempty"`
}

// LogID returns the request log ID, resolving the embedded baseResponse/baseModel promotion.
func (r *RetrieveDatasetsResp) LogID() string {
	if r == nil {
		return ""
	}
	if r.baseResponse.HTTPResponse != nil {
		return r.baseResponse.HTTPResponse.LogID()
	}
	return r.baseModel.LogID()
}

// Response returns the HTTP response metadata associated with this result.
func (r *RetrieveDatasetsResp) Response() HTTPResponse {
	if r == nil {
		return nil
	}
	if r.baseResponse.HTTPResponse != nil {
		return r.baseResponse.HTTPResponse
	}
	return r.baseModel.Response()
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
	HasMore    bool              `json:"has_more"`
}

type listDatasetsResp struct {
	baseResponse
	Data *ListDatasetsResp `json:"data"`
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
