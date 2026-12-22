package coze

import (
	"context"
	"net/http"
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

type DatasetFormatType int

const (
	DatasetFormatTypeText  DatasetFormatType = 0
	DatasetFormatTypeTable DatasetFormatType = 1
	DatasetFormatTypeImage DatasetFormatType = 2
)

type DatasetStatus int

const (
	DatasetStatusEnabled  DatasetStatus = 1
	DatasetStatusDisabled DatasetStatus = 3
)

type SearchType string

const (
	SearchTypeSemantic SearchType = "semantic"
	SearchTypeFullText SearchType = "full_text"
	SearchTypeHybrid   SearchType = "hybrid"
)

type Dataset struct {
	DatasetID   string            `json:"dataset_id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	FormatType  DatasetFormatType `json:"format_type"`
	Status      DatasetStatus     `json:"status"`
	DocCount    int               `json:"doc_count"`
	SliceCount  int               `json:"slice_count"`
	CreatedAt   int64             `json:"created_at"`
	UpdatedAt   int64             `json:"updated_at"`
}

type ListDatasetsReq struct {
	Name       string             `query:"name,omitempty" json:"-"`
	FormatType *DatasetFormatType `query:"format_type,omitempty" json:"-"`
	PageNum    int                `query:"page_num" json:"-"`
	PageSize   int                `query:"page_size" json:"-"`
}

type ListDatasetsResp struct {
	baseModel
	TotalCount  int        `json:"total_count"`
	DatasetList []*Dataset `json:"dataset_list"`
}

type RetrieveDatasetsReq struct {
	DatasetIDs   []string   `json:"dataset_ids"`
	Query        string     `json:"query"`
	SearchType   SearchType `json:"search_type,omitempty"`
	TopK         *int       `json:"top_k,omitempty"`
	MinScore     *float64   `json:"min_score,omitempty"`
	EnableRerank bool       `json:"enable_rerank,omitempty"`
	DocumentIDs  []string   `json:"document_ids,omitempty"`
}

type RetrievedChunk struct {
	SliceID      string            `json:"slice_id"`
	DocumentID   string            `json:"document_id"`
	DocumentName string            `json:"document_name"`
	DatasetID    string            `json:"dataset_id"`
	Content      string            `json:"content"`
	Score        float64           `json:"score"`
	Extra        map[string]string `json:"extra,omitempty"`
}

type RetrieveDatasetsResp struct {
	baseModel
	Chunks []*RetrievedChunk `json:"chunks"`
}

type listDatasetsResp struct {
	baseResponse
	Data *ListDatasetsResp `json:"data"`
}

type retrieveDatasetsResp struct {
	baseResponse
	Data *RetrieveDatasetsResp `json:"data"`
}

func (r ListDatasetsReq) toReq(request *pageRequest) *ListDatasetsReq {
	return &ListDatasetsReq{
		Name:       r.Name,
		FormatType: r.FormatType,
		PageNum:    request.PageNum,
		PageSize:   request.PageSize,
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
