package engine

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/metatube-community/metatube-sdk-go/model"
)

type summaryTransport func(*http.Request) (*http.Response, error)

func (f summaryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestMovieSummaryFallback(t *testing.T) {
	e := Default()
	db, err := e.db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	for _, tc := range []struct {
		name, original, response, want string
	}{
		{"match", "", `{"ppvContent":{"makerContentId":"abc-123","description":"あらすじ"}}`, "あらすじ"},
		{"version mismatch", "", `{"ppvContent":{"makerContentId":"ABC-123A","description":"別版"}}`, ""},
		{"missing maker number", "", `{"ppvContent":{"id":"abc00123","description":"未確認"}}`, ""},
		{"missing details", "", `{"ppvContent":null,"reviewSummary":{"average":4}}`, ""},
		{"network failure", "", "", ""},
		{"existing summary", "original", "", "original"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info := &model.MovieInfo{Provider: "Test", ID: tc.name, Number: "ABC-123", Title: "Title",
				Homepage: "https://example.org/", CoverURL: "https://example.org/cover.jpg", Summary: tc.original}
			e.summaryClient.Transport = summaryTransport(func(req *http.Request) (*http.Response, error) {
				require.Empty(t, tc.original)
				var body string
				switch req.URL.Host + req.URL.Path {
				case "www.javdatabase.com/":
					require.Equal(t, info.Number, req.URL.Query().Get("s"))
					body = `<p class="pcard"><a href="https://www.javdatabase.com/movies/other/">ABC-123A</a></p>
						<p class="pcard"><a href="https://www.javdatabase.com/movies/movie/"> ABC-123 </a></p>`
				case "www.javdatabase.com/movies/movie/":
					body = `<p class="mb-1"><b>Content ID: </b>49abc00123</p>`
				case "api.video.dmm.co.jp/graphql":
					if tc.response == "" {
						return nil, io.ErrUnexpectedEOF
					}
					var query struct{ Variables map[string]any }
					require.NoError(t, json.NewDecoder(req.Body).Decode(&query))
					require.Equal(t, "49abc00123", query.Variables["id"])
					body = `{"data":` + tc.response + `}`
				default:
					t.Fatalf("unexpected request %s", req.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			got, err := e.getMovieInfoWithCallback(nil, info.ID, false, func() (*model.MovieInfo, error) {
				return info, nil
			})
			require.NoError(t, err)
			require.Equal(t, tc.want, got.Summary)
			var saved model.MovieInfo
			require.NoError(t, e.db.Where("provider = ? AND id = ?", "Test", tc.name).First(&saved).Error)
			require.Equal(t, tc.want, saved.Summary)
		})
	}
}
