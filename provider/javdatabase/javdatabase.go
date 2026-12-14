package javdatabase

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/metatube-community/metatube-sdk-go/provider"
)

// LookupContentID reads the Content ID listed on the movie page.
func LookupContentID(client *http.Client, number string) (string, error) {
	results, err := getPage(client, "https://www.javdatabase.com/?post_type=movies&s="+url.QueryEscape(number))
	if err != nil {
		return "", err
	}
	link := results.Find("p.pcard a[href]").FilterFunction(func(_ int, s *goquery.Selection) bool {
		return strings.EqualFold(strings.TrimSpace(s.Text()), number)
	}).First()
	href, ok := link.Attr("href")
	if !ok || !strings.HasPrefix(href, "https://www.javdatabase.com/movies/") {
		return "", provider.ErrInfoNotFound
	}
	detail, err := getPage(client, href)
	if err != nil {
		return "", err
	}
	for _, p := range detail.Find("p.mb-1").EachIter() {
		if id, ok := strings.CutPrefix(strings.TrimSpace(p.Text()), "Content ID:"); ok {
			if id = strings.TrimSpace(id); id != "" {
				return id, nil
			}
		}
	}
	return "", provider.ErrInfoNotFound
}

func getPage(client *http.Client, rawURL string) (*goquery.Document, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MetaTube (+https://github.com/metatube-community/metatube-sdk-go)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("JAVDatabase: %s", resp.Status)
	}
	return goquery.NewDocumentFromReader(resp.Body)
}
