package fanza

import (
	"net/http"

	"github.com/metatube-community/metatube-sdk-go/provider/fanza/internal/graphql"
)

// LookupMovieSummary returns the original maker number and description without inferring a number from the content ID.
func LookupMovieSummary(client *http.Client, id string) (number, summary string, err error) {
	api := graphql.NewClient(graphql.WithHTTPClient(client))
	data, err := api.GetContentPageData(id, graphql.ContentPageDataQueryOptions{IsAv: true})
	if err != nil {
		return "", "", err
	}
	return data.PPVContent.MakerContentID, data.PPVContent.Description, nil
}
