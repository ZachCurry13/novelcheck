// Package transferbridge provides two independent helpers: a Newznab/Torznab
// feed search client and a qBittorrent WebUI v2 API client.
package transferbridge

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// maxBody caps how much of any response body is read.
const maxBody = 10 << 20

// feedClient is used by FeedQuery; its timeout bounds every feed request.
var feedClient = &http.Client{Timeout: 30 * time.Second}

// FeedItem is one search result from a Newznab/Torznab feed.
type FeedItem struct {
	Title     string
	GUID      string
	Link      string
	Size      int64
	Seeders   int
	Peers     int
	MagnetURL string
}

type feedAttr struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type feedXMLItem struct {
	Title string     `xml:"title"`
	GUID  string     `xml:"guid"`
	Link  string     `xml:"link"`
	Size  int64      `xml:"size"`
	Attrs []feedAttr `xml:"attr"` // matches torznab:attr and newznab:attr
}

// FeedQuery searches a Newznab/Torznab endpoint and returns its items sorted
// by Seeders, highest first. An empty categories slice sends an empty cat.
func FeedQuery(ctx context.Context, baseURL, apiKey, query string, categories []int) ([]FeedItem, error) {
	cats := make([]string, len(categories))
	for i, c := range categories {
		cats[i] = strconv.Itoa(c)
	}
	params := url.Values{
		"t":      {"search"},
		"apikey": {apiKey},
		"q":      {query},
		"cat":    {strings.Join(cats, ",")},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		strings.TrimRight(baseURL, "/")+"/api?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("feed request: %w", stripURL(err))
	}
	resp, err := feedClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("feed request: %w", stripURL(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed request: unexpected status %s", resp.Status)
	}

	var doc struct {
		XMLName     xml.Name
		Code        string        `xml:"code,attr"`
		Description string        `xml:"description,attr"`
		Items       []feedXMLItem `xml:"channel>item"`
	}
	if err := xml.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("feed decode: %w", err)
	}
	// Indexers report errors as <error code=".." description=".."/> with status 200.
	if doc.XMLName.Local == "error" {
		return nil, fmt.Errorf("feed error %s: %s", doc.Code, doc.Description)
	}

	items := make([]FeedItem, 0, len(doc.Items))
	for _, x := range doc.Items {
		it := FeedItem{Title: x.Title, GUID: x.GUID, Link: x.Link, Size: x.Size}
		for _, a := range x.Attrs {
			switch a.Name {
			case "seeders":
				it.Seeders, _ = strconv.Atoi(a.Value)
			case "peers":
				it.Peers, _ = strconv.Atoi(a.Value)
			case "magneturl":
				it.MagnetURL = a.Value
			case "size":
				if it.Size == 0 {
					it.Size, _ = strconv.ParseInt(a.Value, 10, 64)
				}
			}
		}
		items = append(items, it)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Seeders > items[j].Seeders })
	return items, nil
}

// stripURL drops the request URL from transport errors so the API key
// never ends up in logs.
func stripURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("%s: %w", ue.Op, ue.Err)
	}
	return err
}
