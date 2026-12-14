package engine

import (
	"strings"

	"github.com/metatube-community/metatube-sdk-go/model"
	"github.com/metatube-community/metatube-sdk-go/provider/fanza"
	"github.com/metatube-community/metatube-sdk-go/provider/javdatabase"
)

func (e *Engine) fillMovieSummary(info *model.MovieInfo) {
	id, err := javdatabase.LookupContentID(e.summaryClient, info.Number)
	if err != nil {
		return
	}
	makerID, summary, err := fanza.LookupMovieSummary(e.summaryClient, id)
	if err == nil && strings.EqualFold(makerID, info.Number) {
		info.Summary = strings.TrimSpace(summary)
	}
}
