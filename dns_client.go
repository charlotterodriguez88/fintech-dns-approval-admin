package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

type DNSClient struct {
	baseURL string
	key     string
	http    *http.Client
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type APIError struct {
	Status int
	Detail string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("infrai request rejected (%d): %s", e.Status, e.Detail)
}

func NewDNSClient() (*DNSClient, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	return &DNSClient{baseURL: "https://api.infrai.cc", key: key, http: &http.Client{Timeout: 15 * time.Second}}, nil
}

func (c *DNSClient) call(method, path string, query url.Values, body any, out any) error {
	var payload []byte
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = encoded
	}
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return err
	}
	u.RawQuery = query.Encode()
	for attempt := 0; attempt < 4; attempt++ {
		var requestBody io.Reader
		if payload != nil {
			requestBody = bytes.NewReader(payload)
		}
		req, err := http.NewRequest(method, u.String(), requestBody)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.http.Do(req)
		if err != nil {
			return err
		}
		var env envelope
		decodeErr := json.NewDecoder(res.Body).Decode(&env)
		res.Body.Close()
		if decodeErr != nil {
			return fmt.Errorf("decode response: %w", decodeErr)
		}
		if res.StatusCode == http.StatusTooManyRequests {
			delay := time.Duration(1<<attempt) * 100 * time.Millisecond
			if retryAfter, parseErr := strconv.Atoi(res.Header.Get("Retry-After")); parseErr == nil && retryAfter > 0 {
				delay = time.Duration(retryAfter) * time.Second
			}
			time.Sleep(delay)
			continue
		}
		if !env.OK {
			return &APIError{Status: res.StatusCode, Detail: string(env.Error)}
		}
		if res.StatusCode >= 500 {
			return fmt.Errorf("upstream status %d", res.StatusCode)
		}
		if out != nil && len(env.Data) > 0 {
			return json.Unmarshal(env.Data, out)
		}
		return nil
	}
	return fmt.Errorf("rate limit retry budget exhausted")
}

type Domain struct {
	ZoneID string `json:"zone_id"`
}
type RecordRequest struct {
	ZoneID     string         `json:"zone_id"`
	RecordType string         `json:"record_type"`
	Name       string         `json:"name"`
	Content    string         `json:"content"`
	TTL        int            `json:"ttl,omitempty"`
	Priority   int            `json:"priority,omitempty"`
	Proxied    bool           `json:"proxied,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}
type Record struct {
	RecordID string `json:"record_id"`
}

func (c *DNSClient) DomainGet(domain string) (Domain, error) {
	var result Domain
	err := c.call(http.MethodGet, "/v1/dns/domain/get", url.Values{"domain": {domain}}, nil, &result)
	return result, err
}

func (c *DNSClient) DomainAdd(domain string) (Domain, error) {
	var result Domain
	err := c.call(http.MethodPost, "/v1/dns/domain/add", nil, map[string]any{"domain": domain}, &result)
	return result, err
}

func (c *DNSClient) UpsertRecord(record RecordRequest) (Record, error) {
	var result Record
	err := c.call(http.MethodPut, "/v1/dns/record/upsert", nil, record, &result)
	return result, err
}

// infrai.dns.record.upsert is the copyable business call used by the service.
