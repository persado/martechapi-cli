package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strconv"
)

// Response is a decoded answer with the raw JSON body, so callers can print
// exactly what the server sent.
type Response[T any] struct {
	Status int
	Header http.Header
	Raw    json.RawMessage
	Value  T
}

func call[T any](ctx context.Context, c *Client, method, path string, query url.Values, in any, noAuth bool) (*Response[T], error) {
	r := Request{Method: method, Path: path, Query: query, NoAuth: noAuth}
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		r.Body, r.ContentType = b, "application/json"
	}
	return do[T](ctx, c, r)
}

func do[T any](ctx context.Context, c *Client, r Request) (*Response[T], error) {
	resp, err := c.Do(ctx, r)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s response: %w", r.Path, err)
	}
	out := &Response[T]{Status: resp.StatusCode, Header: resp.Header, Raw: raw}
	if err := json.Unmarshal(raw, &out.Value); err != nil {
		return nil, fmt.Errorf("decode %s response: %w", r.Path, err)
	}
	return out, nil
}

func waitQuery(wait int) url.Values {
	if wait <= 0 {
		return nil
	}
	return url.Values{"wait": {strconv.Itoa(wait)}}
}

// Score starts a score run. wait (0 to 50 s) holds the request open for the job.
func (c *Client) Score(ctx context.Context, r *ScoreRequest, wait int) (*Response[Job], error) {
	return call[Job](ctx, c, http.MethodPost, "/v1/score", waitQuery(wait), r, false)
}

// Optimize starts an optimize run. wait (0 to 50 s) holds the request open for the job.
func (c *Client) Optimize(ctx context.Context, r *OptimizeRequest, wait int) (*Response[Job], error) {
	return call[Job](ctx, c, http.MethodPost, "/v1/optimize", waitQuery(wait), r, false)
}

// Create starts a create run, which writes variants from a brief.
func (c *Client) Create(ctx context.Context, r *CreateRequest, wait int) (*Response[Job], error) {
	return call[Job](ctx, c, http.MethodPost, "/v1/create", waitQuery(wait), r, false)
}

// Performance predicts the performance of 1 to 10 variants.
func (c *Client) Performance(ctx context.Context, r *PerformanceRequest) (*Response[PerformanceResponse], error) {
	return call[PerformanceResponse](ctx, c, http.MethodPost, "/v1/performance", nil, r, false)
}

// Uplift projects the optimization potential and uplift of one variant.
func (c *Client) Uplift(ctx context.Context, r *UpliftRequest) (*Response[UpliftResponse], error) {
	return call[UpliftResponse](ctx, c, http.MethodPost, "/v1/uplift", nil, r, false)
}

// Job reads a job.
func (c *Client) Job(ctx context.Context, id string) (*Response[Job], error) {
	return call[Job](ctx, c, http.MethodGet, "/v1/jobs/"+url.PathEscape(id), nil, nil, false)
}

// Catalogue reads the channels, display channels, industries and limits.
func (c *Client) Catalogue(ctx context.Context) (*Response[Catalogue], error) {
	return call[Catalogue](ctx, c, http.MethodGet, "/v1/catalogue", nil, nil, false)
}

// Version reads the server's build and spec version. It needs no key.
func (c *Client) Version(ctx context.Context) (*Response[VersionInfo], error) {
	return call[VersionInfo](ctx, c, http.MethodGet, "/version", nil, nil, true)
}

// AssetQuery selects a page of GET /v1/asset/list. Limit 0 uses the server
// default. An empty Bucket lists every bucket. A nil Folder lists every
// folder; a pointer to "" lists the root folder only.
type AssetQuery struct {
	Limit  int
	Cursor string
	Bucket string
	Folder *string
}

// ListAssets reads one page of assets, newest first.
func (c *Client) ListAssets(ctx context.Context, aq AssetQuery) (*Response[AssetList], error) {
	q := url.Values{}
	if aq.Limit > 0 {
		q.Set("limit", strconv.Itoa(aq.Limit))
	}
	if aq.Cursor != "" {
		q.Set("cursor", aq.Cursor)
	}
	if aq.Bucket != "" {
		q.Set("bucket", aq.Bucket)
	}
	if aq.Folder != nil {
		q.Set("folder", *aq.Folder)
	}
	return call[AssetList](ctx, c, http.MethodGet, "/v1/asset/list", q, nil, false)
}

// CreateAsset uploads file, which must hold exactly m.Length bytes.
func (c *Client) CreateAsset(ctx context.Context, m *AssetMetadata, file io.Reader) (*Response[Asset], error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	meta, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="metadata"`)
	h.Set("Content-Type", "application/json")
	part, err := w.CreatePart(h)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(meta); err != nil {
		return nil, err
	}
	h = textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="file"; filename="file"`)
	h.Set("Content-Type", "application/octet-stream")
	if part, err = w.CreatePart(h); err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("read %s: %w", m.Filename, err)
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return do[Asset](ctx, c, Request{Method: http.MethodPost, Path: "/v1/asset/create",
		Body: body.Bytes(), ContentType: w.FormDataContentType()})
}

// AssetLink returns a presigned URL for an asset, valid for one hour.
func (c *Client) AssetLink(ctx context.Context, id string) (*Response[AssetURL], error) {
	return call[AssetURL](ctx, c, http.MethodGet, "/v1/asset/retrieve", url.Values{"id": {id}}, nil, false)
}

// UpdateAsset moves an asset to another path or bucket, or changes its visibility.
func (c *Client) UpdateAsset(ctx context.Context, u *AssetUpdate) (*Response[Asset], error) {
	return call[Asset](ctx, c, http.MethodPost, "/v1/asset/update", nil, u, false)
}

// DeleteAsset deletes an asset.
func (c *Client) DeleteAsset(ctx context.Context, id string) (*Response[AssetDeleted], error) {
	return call[AssetDeleted](ctx, c, http.MethodPost, "/v1/asset/delete", nil, map[string]string{"id": id}, false)
}

// Buckets lists the owner's buckets, system buckets first.
func (c *Client) Buckets(ctx context.Context) (*Response[BucketList], error) {
	return call[BucketList](ctx, c, http.MethodGet, "/v1/asset/buckets", nil, nil, false)
}

// CreateBucket creates a bucket.
func (c *Client) CreateBucket(ctx context.Context, b *BucketCreate) (*Response[Bucket], error) {
	return call[Bucket](ctx, c, http.MethodPost, "/v1/asset/buckets/create", nil, b, false)
}

// RenameBucket changes a bucket's display name.
func (c *Client) RenameBucket(ctx context.Context, b *BucketRename) (*Response[Bucket], error) {
	return call[Bucket](ctx, c, http.MethodPost, "/v1/asset/buckets/rename", nil, b, false)
}

// DeleteBucket deletes an empty bucket.
func (c *Client) DeleteBucket(ctx context.Context, key string) (*Response[BucketDeleted], error) {
	return call[BucketDeleted](ctx, c, http.MethodPost, "/v1/asset/buckets/delete", nil, map[string]string{"key": key}, false)
}

// DownloadAsset streams an asset's bytes. The caller closes the body. The
// response headers carry X-Asset-Filename and the other X-Asset-* fields.
func (c *Client) DownloadAsset(ctx context.Context, id string) (*http.Response, error) {
	return c.Do(ctx, Request{Method: http.MethodGet, Path: "/v1/asset/retrieve",
		Query: url.Values{"id": {id}, "stream": {"true"}}})
}

// Compliance checks text copy against the advertising rules of one market.
func (c *Client) Compliance(ctx context.Context, r *ComplianceRequest) (*Response[ComplianceResponse], error) {
	return call[ComplianceResponse](ctx, c, http.MethodPost, "/v1/compliance", nil, r, false)
}

// ComplianceCreative starts a compliance_creative job for an image or PDF asset.
func (c *Client) ComplianceCreative(ctx context.Context, r *ComplianceCreativeRequest, wait int) (*Response[Job], error) {
	return call[Job](ctx, c, http.MethodPost, "/v1/compliance/creative", waitQuery(wait), r, false)
}

// EmotionTaxonomy lists the emotions and their families.
func (c *Client) EmotionTaxonomy(ctx context.Context) (*Response[EmotionTaxonomy], error) {
	return call[EmotionTaxonomy](ctx, c, http.MethodGet, "/v1/emotions", nil, nil, false)
}

// Emotions detects the emotions of one text.
func (c *Client) Emotions(ctx context.Context, r *EmotionsRequest) (*Response[EmotionsResponse], error) {
	return call[EmotionsResponse](ctx, c, http.MethodPost, "/v1/emotions", nil, r, false)
}

// EmotionScore scores messages by the emotion benchmark of an industry and channel.
func (c *Client) EmotionScore(ctx context.Context, r *EmotionScoreRequest) (*Response[EmotionScoreResponse], error) {
	return call[EmotionScoreResponse](ctx, c, http.MethodPost, "/v1/emotions/score", nil, r, false)
}
