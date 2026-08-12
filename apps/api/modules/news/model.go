package news

import "time"

type Article struct {
	ID                                                  string `json:"id"`
	Title, Summary, Source, SourceDomain, URL, ImageURL string
	PublishedAt                                         *time.Time `json:"publishedAt,omitempty"`
	Score                                               float64    `json:"score"`
	Tags                                                []string   `json:"tags"`
}
