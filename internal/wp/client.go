package wp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	baseURL  string
	endpoint string
	client   *http.Client
}

type wpPost struct {
	GUID struct {
		Rendered string `json:"rendered"`
	} `json:"guid"`
	Title struct {
		Rendered string `json:"rendered"`
	} `json:"title"`
	Links struct {
		Attachment []struct {
			Href string `json:"href"`
		} `json:"wp:attachment"`
	} `json:"_links"`
}

type attachment struct {
	GUID struct {
		Rendered string `json:"rendered"`
	} `json:"guid"`
}

type PostMapping struct {
	PostURL   string
	PostTitle string
	PostLogo  string
}

func NewClient(baseURL, endpoint string) *Client {
	return &Client{
		baseURL:  baseURL,
		endpoint: endpoint,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) GetLatestPost() (*PostMapping, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}
	u.Path = c.endpoint

	q := u.Query()
	q.Set("per_page", "1")
	q.Set("orderby", "date")
	q.Set("order", "desc")
	u.RawQuery = q.Encode()

	resp, err := c.client.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("wp get: %w", err)
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wp status: %s", resp.Status)
	}

	var posts []wpPost
	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return nil, fmt.Errorf("wp decode: %w", err)
	}
	if len(posts) == 0 {
		return nil, fmt.Errorf("no posts")
	}
	latest := posts[0]

	postURL := latest.GUID.Rendered
	title := latest.Title.Rendered

	if len(latest.Links.Attachment) == 0 {
		return &PostMapping{PostURL: postURL, PostTitle: title, PostLogo: ""}, nil
	}

	attURL := latest.Links.Attachment[0].Href
	ar, err := c.client.Get(attURL)
	if err != nil {
		return nil, fmt.Errorf("wp attach get: %w", err)
	}
	defer ar.Body.Close()
	if ar.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wp attach status: %s", ar.Status)
	}
	var atts []attachment
	if err := json.NewDecoder(ar.Body).Decode(&atts); err != nil {
		return nil, fmt.Errorf("wp attach decode: %w", err)
	}
	var logo string
	if len(atts) > 0 {
		logo = atts[0].GUID.Rendered
	}

	return &PostMapping{
		PostURL:   postURL,
		PostTitle: title,
		PostLogo:  logo,
	}, nil
}
