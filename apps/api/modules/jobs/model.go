package jobs

import "time"

type Listing struct {
	ID, Title, Company, Location, Description, RedirectURL string
	CreatedAt                                              *time.Time `json:"createdAt,omitempty"`
	Tags                                                   []string   `json:"tags"`
	FetchedAt                                              time.Time  `json:"fetchedAt"`
}
type SearchResponse struct {
	Total int       `json:"total"`
	Page  int       `json:"page"`
	Size  int       `json:"size"`
	Items []Listing `json:"items"`
}
