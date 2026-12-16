package httpcheck

import (
	"bytes"
	"checkurls/internal/model"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	maxReadNoContains = 64 * 1024
	maxReadContains   = 1024 * 1024
)

type Checker struct {
	Client   *http.Client
	Contians string
	Timeout  time.Duration
}

func NewChecker(timeout time.Duration, contains string) *Checker {
	c := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &Checker{Client: c, Timeout: timeout, Contians: contains}
}

// Check выполняет одну проверку URL и возвращает result
func (c *Checker) Check(parent context.Context, rawURL string) model.Result {
	res := model.Result{URL: rawURL}

	ctx, cancel := context.WithTimeout(parent, c.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		res.Error = fmt.Sprintf("new request: %v", err)
		return res
	}

	start := time.Now()
	resp, err := c.Client.Do(req)
	res.TTFB = time.Since(start)

	if err != nil {
		res.Error = classifyErr(err)
		res.Finalize()
		return res
	}
	defer resp.Body.Close()

	res.Status = resp.StatusCode
	res.OK = resp.StatusCode >= 200 && resp.StatusCode <= 299

	if resp.StatusCode >= 300 && resp.StatusCode <= 399 {
		if loc := resp.Header.Get("Location"); loc != "" {
			res.Location = loc
		}
	}

	limit := int64(maxReadNoContains)
	if c.Contians != "" {
		limit = int64(maxReadContains)
	}

	b, readN, readErr := readUpTo(resp.Body, limit)
	res.SizeBytes = readN
	if readErr != nil {
		res.Error = classifyErr(readErr)
		res.Finalize()
		return res
	}

	if c.Contians != "" {
		res.Match = bytes.Contains(b, []byte(c.Contians))
	} else {
		res.Match = false
	}

	res.Finalize()
	return res
}

func readUpTo(r io.Reader, n int64) ([]byte, int64, error) {
	lr := io.LimitReader(r, n)
	b, err := io.ReadAll(lr)
	return b, int64(len(b)), err
}

func classifyErr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
