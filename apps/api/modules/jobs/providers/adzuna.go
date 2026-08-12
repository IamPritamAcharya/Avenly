package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Adzuna struct {
	AppID, AppKey, Country string
	Client                 *http.Client
}
type Job struct {
	ID, Title, Description, RedirectURL, Created string
	Company                                      struct {
		DisplayName string `json:"display_name"`
	} `json:"company"`
	Location struct {
		DisplayName string `json:"display_name"`
	} `json:"location"`
}

func (a Adzuna) Search(ctx context.Context, what string) ([]Job, error) {
	if a.AppID == "" || a.AppKey == "" {
		return nil, fmt.Errorf("missing Adzuna credentials")
	}
	c := a.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	country := a.Country
	if country == "" {
		country = "in"
	}
	u := fmt.Sprintf("https://api.adzuna.com/v1/api/jobs/%s/search/1?app_id=%s&app_key=%s&results_per_page=10&sort_by=date&what=%s", country, url.QueryEscape(a.AppID), url.QueryEscape(a.AppKey), url.QueryEscape(what))
	q, e := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if e != nil {
		return nil, e
	}
	r, e := c.Do(q)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode < 200 || r.StatusCode > 299 {
		return nil, fmt.Errorf("Adzuna status %d", r.StatusCode)
	}
	var x struct {
		Results []Job `json:"results"`
	}
	e = json.NewDecoder(r.Body).Decode(&x)
	return x.Results, e
}
