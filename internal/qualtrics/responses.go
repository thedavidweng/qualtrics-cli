package qualtrics

import (
	"bytes"
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"

	"github.com/thedavidweng/qualtrics-cli/internal/errors"
)

const maxDownloadBody = 200 << 20

type JobStatus string

const (
	JobInProgress JobStatus = "inProgress"
	JobComplete   JobStatus = "complete"
	JobFailed     JobStatus = "failed"
)

type ExportRequest struct {
	SurveyID             string   `json:"surveyId"`
	Format               string   `json:"format"`
	UseLabels            *bool    `json:"useLabels,omitempty"`
	TimeZone             string   `json:"timeZone,omitempty"`
	Compress             *bool    `json:"compress,omitempty"`
	BreakoutSets         []string `json:"breakoutSets,omitempty"`
	SeenUnansweredRecode string   `json:"seenUnansweredRecode,omitempty"`
}

type ExportStart struct {
	ProgressID string `json:"progressId"`
}

type Job struct {
	ProgressID      string    `json:"progressId,omitempty"`
	Status          JobStatus `json:"status,omitempty"`
	PercentComplete float64   `json:"percentComplete,omitempty"`
	FileID          string    `json:"fileId,omitempty"`
}

type ExportStatus = Job

type ImportStatus = Job

func (c *Client) StartExport(ctx context.Context, req *ExportRequest) (ExportStart, error) {
	var out ExportStart
	if err := c.Do(ctx, "POST", "/responseexports", req, &out); err != nil {
		return ExportStart{}, err
	}
	return out, nil
}

func (c *Client) GetExport(ctx context.Context, progressID string) (ExportStatus, error) {
	var out ExportStatus
	if err := c.Do(ctx, "GET", "/responseexports/"+progressID, nil, &out); err != nil {
		return ExportStatus{}, err
	}
	return out, nil
}

func (c *Client) DownloadToWriter(ctx context.Context, path string, w io.Writer) (filename string, err error) {
	err = c.doWithRetry(ctx, maxRetries+1, func() (*http.Request, error) {
		return c.newRequest(ctx, "GET", path, nil)
	}, func(resp *http.Response) error {
		filename = filenameFromDisposition(resp.Header.Get("Content-Disposition"))
		if _, err := io.Copy(w, io.LimitReader(resp.Body, maxDownloadBody)); err != nil {
			return errors.New(errors.NetworkUnreachable, "failed to read download", errors.CatNetwork, false, err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return filename, nil
}

func (c *Client) Download(ctx context.Context, path string) (data []byte, filename string, err error) {
	var buf bytes.Buffer
	filename, err = c.DownloadToWriter(ctx, path, &buf)
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), filename, nil
}

func (c *Client) DownloadExportToWriter(ctx context.Context, progressID string, w io.Writer) (filename string, err error) {
	return c.DownloadToWriter(ctx, "/responseexports/"+progressID+"/file", w)
}

func (c *Client) DownloadExport(ctx context.Context, progressID string) (data []byte, filename string, err error) {
	return c.Download(ctx, "/responseexports/"+progressID+"/file")
}

func filenameFromDisposition(value string) string {
	if value == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType(value)
	if err != nil {
		return ""
	}
	return params["filename"]
}

type ImportStart struct {
	ProgressID string `json:"progressId"`
}

func (c *Client) StartImport(ctx context.Context, surveyID string) (ImportStart, error) {
	var out ImportStart
	req := map[string]string{"surveyId": surveyID}
	if err := c.Do(ctx, "POST", "/responseimports", req, &out); err != nil {
		return ImportStart{}, err
	}
	return out, nil
}

func (c *Client) GetImport(ctx context.Context, progressID string) (ImportStatus, error) {
	var out ImportStatus
	if err := c.Do(ctx, "GET", "/responseimports/"+progressID, nil, &out); err != nil {
		return ImportStatus{}, err
	}
	return out, nil
}

func (c *Client) UploadImportFromReader(ctx context.Context, progressID string, r io.Reader, filename string) error {
	pr, pw := io.Pipe()
	w := multipart.NewWriter(pw)
	go func() {
		part, err := w.CreateFormFile("file", filename)
		if err == nil {
			_, err = io.Copy(part, r)
		}
		if err == nil {
			err = w.Close()
		}
		_ = pw.CloseWithError(err)
	}()

	url := c.BaseURL + "/responseimports/" + progressID + "/file"
	req, err := http.NewRequestWithContext(ctx, "POST", url, pr)
	if err != nil {
		return errors.New(errors.InternalError, "failed to build request", errors.CatInternal, false, err)
	}
	req.Header.Set("X-API-TOKEN", c.Token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return errors.New(errors.NetworkUnreachable, "upload failed", errors.CatNetwork, false, err)
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	_ = resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr, _ := mapStatus(resp.StatusCode, raw)
		return apiErr
	}
	return nil
}

func (c *Client) UploadImport(ctx context.Context, progressID string, content []byte, filename string) error {
	return c.UploadImportFromReader(ctx, progressID, bytes.NewReader(content), filename)
}
