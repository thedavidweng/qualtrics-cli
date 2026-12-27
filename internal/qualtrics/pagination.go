package qualtrics

import (
	"context"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const maxParallelPages = 8

type ListOptions struct {
	Offset int
	Limit  int

	// follow is the exact path+query of a server-supplied nextPage URL (or a
	// continuation-token continuation) to request instead of the numeric
	// offset/limit form. It is internal continuation state threaded through
	// by CollectAll; callers only ever set Offset and Limit.
	follow string
}

func (o ListOptions) Query() url.Values {
	q := url.Values{}
	if o.Offset > 0 {
		q.Set("offset", strconv.Itoa(o.Offset))
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	return q
}

func appendQueryInt(sb *strings.Builder, sep byte, name string, value int) {
	sb.WriteByte(sep)
	sb.WriteString(name)
	sb.WriteByte('=')
	var digits [20]byte
	sb.Write(strconv.AppendInt(digits[:0], int64(value), 10))
}

func pathWithQuery(path string, opts ListOptions) string {
	if opts.Offset <= 0 && opts.Limit <= 0 {
		return path
	}
	var sb strings.Builder
	sb.Grow(len(path) + 64)
	sb.WriteString(path)
	if opts.Limit > 0 {
		appendQueryInt(&sb, '?', "limit", opts.Limit)
	}
	if opts.Offset > 0 {
		sep := byte('?')
		if opts.Limit > 0 {
			sep = '&'
		}
		appendQueryInt(&sb, sep, "offset", opts.Offset)
	}
	return sb.String()
}

type Page[T any] struct {
	Items      []T
	Total      int
	NextOffset int
	HasMore    bool

	// follow carries the server-supplied continuation for the next page;
	// numeric reports whether NextOffset interpretation is meaningful.
	follow  string
	numeric bool
}

func NewPage[T any](items []T, total, nextOffset int) Page[T] {
	return Page[T]{
		Items:      items,
		Total:      total,
		NextOffset: nextOffset,
		HasMore:    nextOffset >= 0,
		numeric:    nextOffset >= 0,
	}
}

type PageFetcher[T any] func(context.Context, ListOptions) (Page[T], error)

// CollectAll walks every page of a list endpoint. Numeric offset pagination
// is fetched in parallel waves of at most maxParallelPages requests while
// preserving exact page order; continuation-token pagination is inherently
// sequential (each token depends on the previous response) and is never
// speculatively parallelized.
func CollectAll[T any](ctx context.Context, fetch PageFetcher[T], pageSize int) ([]T, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	first, err := fetch(ctx, ListOptions{Offset: 0, Limit: pageSize})
	if err != nil {
		return nil, err
	}
	if !first.HasMore {
		return first.Items, nil
	}
	if !first.numeric {
		return collectSequential(ctx, fetch, pageSize, first)
	}
	stride := first.NextOffset
	if stride <= 0 {
		return collectSequential(ctx, fetch, pageSize, first)
	}
	return collectParallel(ctx, fetch, pageSize, first, stride)
}

func collectSequential[T any](ctx context.Context, fetch PageFetcher[T], pageSize int, first Page[T]) ([]T, error) {
	all := append([]T{}, first.Items...)
	page := first
	opts := ListOptions{Offset: 0, Limit: pageSize}
	visited := map[string]bool{}
	for page.HasMore {
		if page.numeric {
			if page.NextOffset <= opts.Offset {
				return all, nil
			}
			opts.Offset = page.NextOffset
		} else {
			if page.follow == "" || page.follow == opts.follow || visited[page.follow] {
				return all, nil
			}
			visited[page.follow] = true
			opts.follow = page.follow
		}
		next, err := fetch(ctx, opts)
		if err != nil {
			return nil, err
		}
		all = append(all, next.Items...)
		page = next
	}
	return all, nil
}

func collectParallel[T any](ctx context.Context, fetch PageFetcher[T], pageSize int, first Page[T], stride int) ([]T, error) {
	all := slices.Grow([]T{}, len(first.Items))
	all = append(all, first.Items...)
	offset := first.NextOffset
	for {
		var offsets [maxParallelPages]int
		for i := range offsets {
			offsets[i] = offset + i*stride
		}
		pages, err := fetchWave(ctx, fetch, offsets[:], pageSize)
		if err != nil {
			return nil, err
		}
		done := false
		waveItems := 0
		pageCount := 0
		for i, page := range pages {
			waveItems += len(page.Items)
			pageCount = i + 1
			if !page.HasMore {
				done = true
				break
			}
		}
		all = slices.Grow(all, waveItems)
		for _, page := range pages[:pageCount] {
			all = append(all, page.Items...)
		}
		if done {
			return all, nil
		}
		offset += maxParallelPages * stride
	}
}

// fetchWave fetches a bounded batch of numeric-offset pages concurrently.
// The first error cancels the remaining fetches; the wait group guarantees
// no goroutine outlives the call.
func fetchWave[T any](ctx context.Context, fetch PageFetcher[T], offsets []int, pageSize int) ([]Page[T], error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	pages := make([]Page[T], len(offsets))
	errs := make([]error, len(offsets))
	var once sync.Once
	var wg sync.WaitGroup
	for i, off := range offsets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			page, err := fetch(ctx, ListOptions{Offset: off, Limit: pageSize})
			if err != nil {
				once.Do(cancel)
			}
			pages[i] = page
			errs[i] = err
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return pages, nil
}

func Paginate[T any](ctx context.Context, fetch PageFetcher[T], pageSize int) ([]T, error) {
	return CollectAll(ctx, fetch, pageSize)
}

type listResponse[T any] struct {
	Elements          []T    `json:"elements"`
	NextPage          string `json:"nextPage"`
	ContinuationToken string `json:"continuationToken"`
}

// listPage fetches one page of a list endpoint and derives the continuation.
// Per docs/adr/0003-pagination.md the wire conventions are: numeric offsets
// (offset/limit), continuation tokens, and nextPage URLs. A nextPage URL is
// interpreted as an offset cursor when it carries a numeric offset parameter
// and as an opaque cursor otherwise; the continuation is propagated verbatim
// so token endpoints (e.g. mailing-list contacts) keep advancing. Malformed
// or non-advancing cursors end the listing.
func listPage[T any](ctx context.Context, c *Client, path string, opts ListOptions) (Page[T], error) {
	reqPath := path
	if opts.follow != "" {
		reqPath = opts.follow
	}
	var out listResponse[T]
	if err := c.get(ctx, reqPath, &out); err != nil {
		return Page[T]{}, err
	}
	page := Page[T]{Items: out.Elements, Total: len(out.Elements), NextOffset: -1}
	switch {
	case out.NextPage != "":
		follow, numeric, nextOffset := interpretNextPage(c, out.NextPage)
		if follow == "" || follow == reqPath {
			return page, nil
		}
		page.HasMore = true
		page.follow = follow
		page.numeric = numeric
		if numeric {
			page.NextOffset = nextOffset
		}
	case out.ContinuationToken != "":
		follow := continuationURL(reqPath, out.ContinuationToken)
		if follow == "" || follow == reqPath {
			return page, nil
		}
		page.HasMore = true
		page.follow = follow
	case opts.Limit > 0 && len(out.Elements) >= opts.Limit:
		page.HasMore = true
		page.numeric = true
		page.NextOffset = opts.Offset + len(out.Elements)
	}
	return page, nil
}

// interpretNextPage reduces a nextPage URL to the path+query form the client
// can follow, plus the numeric offset it carries when present.
func interpretNextPage(c *Client, nextPage string) (follow string, numeric bool, offset int) {
	u, err := url.Parse(nextPage)
	if err != nil || u.Path == "" {
		return "", false, 0
	}
	path := u.EscapedPath()
	if basePath := c.escapedBasePath(); basePath != "" && basePath != "/" {
		trimmed, found := strings.CutPrefix(path, basePath)
		if !found {
			return "", false, 0
		}
		path = trimmed
	}
	if path == "" {
		path = "/"
	}
	follow = path
	if u.RawQuery != "" {
		follow += "?" + u.RawQuery
	}
	if raw := u.Query().Get("offset"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			return follow, true, n
		}
	}
	return follow, false, 0
}

// continuationURL threads a continuation token back onto the current request
// path, replacing any token the current request already carried.
func continuationURL(reqPath, token string) string {
	if token == "" {
		return ""
	}
	path, rawQuery, _ := strings.Cut(reqPath, "?")
	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		q = url.Values{}
	}
	if q.Get("continuationToken") == token {
		return reqPath
	}
	q.Set("continuationToken", token)
	return path + "?" + q.Encode()
}
