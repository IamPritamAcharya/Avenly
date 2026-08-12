package contests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Contest struct {
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	StartTime int64  `json:"startTime"`
	Link      string `json:"link"`
}
type Service struct {
	Client *http.Client
	DB     *pgxpool.Pool
	Cache  *redis.Client
}

func (s Service) client() *http.Client {
	if s.Client != nil {
		return s.Client
	}
	return &http.Client{Timeout: 10 * time.Second}
}
func (s Service) cached(ctx context.Context, key string, out any, fetch func() error) error {
	if s.Cache != nil {
		if v, e := s.Cache.Get(ctx, key).Bytes(); e == nil {
			return json.Unmarshal(v, out)
		}
	}
	if e := fetch(); e != nil {
		return e
	}
	if s.Cache != nil {
		if b, e := json.Marshal(out); e == nil {
			_ = s.Cache.Set(ctx, key, b, 10*time.Minute).Err()
		}
	}
	return nil
}
func (s Service) List(ctx context.Context) ([]Contest, error) {
	out := []Contest{}
	e := s.cached(ctx, "contests:all", &out, func() error {
		cf, e := s.codeforces(ctx)
		if e != nil {
			return e
		}
		cc, _ := s.codechef(ctx)
		lc, _ := s.leetcodeContests(ctx)
		out = append(out, cf...)
		out = append(out, cc...)
		out = append(out, lc...)
		sort.Slice(out, func(i, j int) bool { return out[i].StartTime < out[j].StartTime })
		return s.store(ctx, out)
	})
	return out, e
}
func (s Service) store(ctx context.Context, x []Contest) error {
	if s.DB == nil {
		return nil
	}
	for _, v := range x {
		_, e := s.DB.Exec(ctx, `insert into contests(provider,external_id,name,start_time,url) values($1,$2,$3,to_timestamp($4),$5) on conflict(provider,external_id) do update set name=excluded.name,start_time=excluded.start_time,url=excluded.url,updated_at=now()`, v.Platform, v.Link, v.Name, v.StartTime, v.Link)
		if e != nil {
			return e
		}
	}
	return nil
}
func (s Service) codeforces(ctx context.Context) ([]Contest, error) {
	r, e := http.NewRequestWithContext(ctx, http.MethodGet, "https://codeforces.com/api/contest.list?gym=false", nil)
	if e != nil {
		return nil, e
	}
	z, e := s.client().Do(r)
	if e != nil {
		return nil, e
	}
	defer z.Body.Close()
	if z.StatusCode/100 != 2 {
		return nil, fmt.Errorf("Codeforces status %d", z.StatusCode)
	}
	var d struct {
		Result []struct {
			ID          int
			Name, Phase string
			Start       int64 `json:"startTimeSeconds"`
		} `json:"result"`
	}
	if e = json.NewDecoder(z.Body).Decode(&d); e != nil {
		return nil, e
	}
	o := []Contest{}
	for _, v := range d.Result {
		if v.Phase == "BEFORE" {
			o = append(o, Contest{v.Name, "Codeforces", v.Start, fmt.Sprintf("https://codeforces.com/contest/%d", v.ID)})
		}
	}
	return o, nil
}
func (s Service) codechef(ctx context.Context) ([]Contest, error) {
	r, e := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.codechef.com/api/list/contests/all?sort_by=START&sorting_order=asc&offset=0&mode=all", nil)
	if e != nil {
		return nil, e
	}
	r.Header.Set("User-Agent", "Avenly/1.0")
	z, e := s.client().Do(r)
	if e != nil {
		return nil, e
	}
	defer z.Body.Close()
	var d struct {
		Future []struct {
			Code  string `json:"contest_code"`
			Name  string `json:"contest_name"`
			Start string `json:"contest_start_date"`
		} `json:"future_contests"`
		Present []struct {
			Code  string `json:"contest_code"`
			Name  string `json:"contest_name"`
			Start string `json:"contest_start_date"`
		} `json:"present_contests"`
	}
	if e = json.NewDecoder(z.Body).Decode(&d); e != nil {
		return nil, e
	}
	o := []Contest{}
	add := func(x []struct {
		Code  string `json:"contest_code"`
		Name  string `json:"contest_name"`
		Start string `json:"contest_start_date"`
	}) {
		for _, v := range x {
			t, e := time.ParseInLocation("02 Jan 2006 15:04:05", strings.Join(strings.Fields(v.Start), " "), time.FixedZone("IST", 19800))
			if e == nil {
				o = append(o, Contest{v.Name, "CodeChef", t.Unix(), "https://www.codechef.com/" + v.Code})
			}
		}
	}
	add(d.Future)
	add(d.Present)
	return o, nil
}
func (s Service) leetcodeContests(ctx context.Context) ([]Contest, error) {
	var d struct {
		Data struct {
			Upcoming []struct {
				Title string `json:"title"`
				Slug  string `json:"titleSlug"`
				Start int64  `json:"startTime"`
			} `json:"upcomingContests"`
		} `json:"data"`
	}
	e := s.graphQL(ctx, `query { upcomingContests { title titleSlug startTime } }`, map[string]any{}, &d)
	if e != nil {
		return nil, e
	}
	o := []Contest{}
	for _, v := range d.Data.Upcoming {
		o = append(o, Contest{v.Title, "LeetCode", v.Start, "https://leetcode.com/contest/" + v.Slug})
	}
	return o, nil
}
func (s Service) graphQL(ctx context.Context, q string, vars map[string]any, out any) error {
	b, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	r, e := http.NewRequestWithContext(ctx, http.MethodPost, "https://leetcode.com/graphql", bytes.NewReader(b))
	if e != nil {
		return e
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("User-Agent", "Mozilla/5.0")
	z, e := s.client().Do(r)
	if e != nil {
		return e
	}
	defer z.Body.Close()
	if z.StatusCode/100 != 2 {
		return fmt.Errorf("LeetCode status %d", z.StatusCode)
	}
	return json.NewDecoder(z.Body).Decode(out)
}
func (s Service) GetLeetCode(ctx context.Context, kind, user string, year int) (any, error) {
	var q string
	vars := map[string]any{"username": user}
	switch kind {
	case "recent":
		q = `query($username:String!){recentSubmissionList(username:$username){title titleSlug timestamp statusDisplay lang}}`
	case "solved":
		q = `query($username:String!){allQuestionsCount{difficulty count} matchedUser(username:$username){problemsSolvedBeatsStats{difficulty percentage} submitStatsGlobal{acSubmissionNum{difficulty count}}}}`
	case "calendar":
		q = `query($username:String!,$year:Int){matchedUser(username:$username){userCalendar(year:$year){activeYears streak totalActiveDays submissionCalendar}}}`
		vars["year"] = year
	default:
		return nil, fmt.Errorf("unknown LeetCode query")
	}
	var out map[string]any
	e := s.cached(ctx, "leetcode:"+kind+":"+user+fmt.Sprint(year), &out, func() error { return s.graphQL(ctx, q, vars, &out) })
	return out, e
}
func (s Service) GetGFG(ctx context.Context, user string) (map[string]int, error) {
	key := "gfg:" + user
	out := map[string]int{}
	e := s.cached(ctx, key, &out, func() error {
		r, e := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.geeksforgeeks.org/user/"+url.PathEscape(user), nil)
		if e != nil {
			return e
		}
		z, e := s.client().Do(r)
		if e != nil {
			return e
		}
		defer z.Body.Close()
		var html string
		b := new(bytes.Buffer)
		_, _ = b.ReadFrom(z.Body)
		html = b.String()
		m := regexp.MustCompile(`/_next/static/([A-Za-z0-9_-]+)/_ssgManifest\\.js`).FindStringSubmatch(html)
		if len(m) != 2 {
			return fmt.Errorf("GFG build id not found")
		}
		u := fmt.Sprintf("https://www.geeksforgeeks.org/gfg-assets/_next/data/%s/user/%s.json", m[1], url.PathEscape(user))
		r, e = http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if e != nil {
			return e
		}
		z, e = s.client().Do(r)
		if e != nil {
			return e
		}
		defer z.Body.Close()
		var d struct {
			PageProps struct {
				HeatMapData struct {
					Result map[string]int `json:"result"`
				} `json:"heatMapData"`
			} `json:"pageProps"`
		}
		if e = json.NewDecoder(z.Body).Decode(&d); e != nil {
			return e
		}
		out = d.PageProps.HeatMapData.Result
		if out == nil {
			out = map[string]int{}
		}
		return nil
	})
	return out, e
}
