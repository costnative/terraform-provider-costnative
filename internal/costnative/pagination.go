package costnative

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"maps"
	"net/url"
)

// Links are the URLs of a page and its neighbours.
type Links struct {
	Self  string `json:"self"`
	First string `json:"first,omitempty"`
	Prev  string `json:"prev,omitempty"`
	Next  string `json:"next,omitempty"`
	Last  string `json:"last,omitempty"`
}

// HasNextPage returns true if there are more pages available.
func (l Links) HasNextPage() bool {
	return l.Next != ""
}

// HasPrevPage returns true if there is a previous page.
func (l Links) HasPrevPage() bool {
	return l.Prev != ""
}

// Page is one page of a list. The All method beside each List method walks them all.
type Page[T any] struct {
	Links Links `json:"links"`
	Data  []T   `json:"data"`
}

// versionedPage is a page with the version of the data it was read from, which only cost rows state.
type versionedPage[T any] struct {
	Page[T]
	Meta struct {
		DataVersion string `json:"dataVersion"`
	} `json:"meta"`
}

var errRepeatedPage = errors.New("costnative: the list links to a page it already answered, so it has no end")

// walk reads a list page by page, from the page args names or the first. It asks for the largest pages
// the operation serves unless args names a size. Each next page is requested at the operation's own
// path with the query of the page's next link: the link's host and path are the server's view of itself,
// which a gateway can replace, and the token must go nowhere the client was not pointed. A page that says
// which version of the data it was read from holds the rest of the list to it, so a sync between two
// pages fails the walk with a conflict instead of repeating or losing items.
func walk[T any](ctx context.Context, c *Client, op operation, args call, opts []RequestOption) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var none T
		query := url.Values{}
		for name, values := range args.query {
			query[name] = values
		}
		if query.Get("limit") == "" {
			setCount(query, "limit", op.largestPage)
		}
		read := map[string]bool{}
		for {
			// A copy, because sending adds the client's workspace, and read holds the queries as the links state them.
			page, err := send[versionedPage[T]](ctx, c, op, call{ids: args.ids, query: maps.Clone(query)}, opts)
			if err != nil {
				yield(none, err)
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			// An empty page ends the list even when it links on, so a wrong link cannot keep it going.
			if !page.Links.HasNextPage() || len(page.Data) == 0 {
				return
			}
			next, err := url.Parse(page.Links.Next)
			if err != nil {
				yield(none, fmt.Errorf("costnative: the next page's link is no URL: %w", err))
				return
			}
			read[query.Encode()] = true
			query = next.Query()
			if page.Meta.DataVersion != "" {
				query.Set("dataVersion", page.Meta.DataVersion)
			}
			if read[query.Encode()] {
				yield(none, errRepeatedPage)
				return
			}
		}
	}
}
