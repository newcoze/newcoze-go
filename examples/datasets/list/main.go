package main

import (
	"context"
	"fmt"
	"os"

	"github.com/newcoze/newcoze-go"
)

func main() {
	token := os.Getenv("NEWCOZE_API_TOKEN")
	authCli := newcoze.NewTokenAuth(token)
	client := newcoze.NewAPI(authCli, os.Getenv("NEWCOZE_API_BASE"))

	ctx := context.Background()
	pager, err := client.Datasets.List(ctx, &newcoze.ListDatasetsReq{
		PageNum:  1,
		PageSize: 20,
	})
	if err != nil {
		fmt.Printf("Error listing datasets: %v\n", err)
		return
	}

	var ids []string
	for pager.Next() {
		ds := pager.Current()
		fmt.Printf("Dataset: id=%s name=%s docs=%d slices=%d\n", ds.DatasetID, ds.Name, ds.DocCount, ds.SliceCount)
		ids = append(ids, ds.DatasetID)
	}
	if err := pager.Err(); err != nil {
		fmt.Printf("Pager error: %v\n", err)
		return
	}

	if len(ids) > 0 {
		vers, err := client.Datasets.ListVersions(ctx, &newcoze.ListDatasetVersionsReq{DatasetID: ids[0]})
		if err != nil {
			fmt.Printf("Error listing dataset versions: %v\n", err)
			return
		}
		fmt.Printf("Active versions: %d\n", len(vers.Versions))
		ret, err := client.Datasets.Retrieve(ctx, &newcoze.RetrieveDatasetsReq{
			Datasets:   []*newcoze.DatasetRef{{DatasetID: ids[0], Version: "latest"}},
			Query:      "quick start",
			SearchType: newcoze.SearchTypeHybrid,
		})
		if err != nil {
			fmt.Printf("Error retrieving dataset: %v\n", err)
			return
		}
		for _, chunk := range ret.Chunks {
			fmt.Printf("Chunk: score=%.3f doc=%s content=%s\n", chunk.Score, chunk.DocumentName, chunk.Content)
		}
	}
}
