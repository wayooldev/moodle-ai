package moodle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client talks to a Moodle/Open LMS REST endpoint with a user wstoken.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Call(wsfunction string, params map[string]any) (any, error) {
	body := url.Values{}
	body.Set("wstoken", c.token)
	body.Set("wsfunction", wsfunction)
	body.Set("moodlewsrestformat", "json")
	encodeParams(body, "", params)

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/webservice/rest/server.php", strings.NewReader(body.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var data any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("moodle decode: %w", err)
	}
	if obj, ok := data.(map[string]any); ok {
		if _, has := obj["exception"]; has {
			code := asString(obj["errorcode"])
			if code == "" {
				code = "unknown"
			}
			msg := asString(obj["message"])
			if msg == "" {
				msg = asString(obj["exception"])
			}
			return nil, fmt.Errorf("Moodle error (%s): %s", code, msg)
		}
	}
	return data, nil
}

func encodeParams(body url.Values, prefix string, value any) {
	switch v := value.(type) {
	case nil:
		return
	case map[string]any:
		for k, item := range v {
			key := k
			if prefix != "" {
				key = prefix + "[" + k + "]"
			}
			encodeParams(body, key, item)
		}
	case []any:
		for i, item := range v {
			key := prefix + "[" + strconv.Itoa(i) + "]"
			encodeParams(body, key, item)
		}
	case []int:
		for i, item := range v {
			body.Set(prefix+"["+strconv.Itoa(i)+"]", strconv.Itoa(item))
		}
	default:
		if prefix != "" {
			body.Set(prefix, fmt.Sprint(v))
		}
	}
}

func (c *Client) GetSiteInfo() (map[string]any, error) {
	data, err := c.Call("core_webservice_get_site_info", nil)
	if err != nil {
		return nil, err
	}
	obj, _ := data.(map[string]any)
	return obj, nil
}

func (c *Client) GetEnrolledCourses(userid int) ([]map[string]any, error) {
	data, err := c.Call("core_enrol_get_users_courses", map[string]any{"userid": userid})
	if err != nil {
		return nil, err
	}
	list, _ := data.([]any)
	out := make([]map[string]any, 0, len(list))
	for _, item := range list {
		if obj, ok := item.(map[string]any); ok {
			out = append(out, obj)
		}
	}
	return out, nil
}

func (c *Client) GetCourseContents(courseid int) (any, error) {
	return c.Call("core_course_get_contents", map[string]any{"courseid": courseid})
}

func (c *Client) GetAssignmentsNormalized(courseids []int) ([]Assignment, error) {
	ids := make([]any, len(courseids))
	for i, id := range courseids {
		ids[i] = id
	}
	data, err := c.Call("mod_assign_get_assignments", map[string]any{"courseids": ids})
	if err != nil {
		return nil, err
	}
	return NormalizeAssignments(data), nil
}

type CalendarResult struct {
	Events []CalendarEvent `json:"events"`
	Source string          `json:"source"`
}

func (c *Client) GetCalendarEvents(timestart, timeend *int64) CalendarResult {
	now := time.Now().Unix()
	start := now - 7*86400
	if timestart != nil {
		start = *timestart
	}
	end := start + 60*86400
	if timeend != nil {
		end = *timeend
	}

	data, err := c.Call("core_calendar_get_calendar_events", map[string]any{
		"options": map[string]any{"userevents": 1, "siteevents": 1},
		"events": map[string]any{
			"eventids":    []any{},
			"courseids":   []any{},
			"groupids":    []any{},
			"categoryids": []any{},
		},
	})
	if err == nil {
		normalized := NormalizeCalendarEvents(data)
		filtered := make([]CalendarEvent, 0, len(normalized))
		for _, e := range normalized {
			if e.TimeStart == nil {
				continue
			}
			if *e.TimeStart >= start && *e.TimeStart <= end {
				filtered = append(filtered, e)
			}
		}
		return CalendarResult{Events: filtered, Source: "core_calendar_get_calendar_events"}
	}

	data, err = c.Call("core_calendar_get_action_events_by_timesort", map[string]any{
		"timesortfrom": start,
		"timesortto":   end,
		"limitnum":     50,
	})
	if err == nil {
		return CalendarResult{Events: NormalizeCalendarEvents(data), Source: "core_calendar_get_action_events_by_timesort"}
	}
	return CalendarResult{Events: []CalendarEvent{}, Source: "fallback_empty"}
}

type ConnectionInfo struct {
	Sitename *string `json:"sitename"`
	Username *string `json:"username"`
	UserID   *int    `json:"userid"`
	Release  *string `json:"release"`
}

func (c *Client) TestConnection() (ConnectionInfo, error) {
	site, err := c.GetSiteInfo()
	if err != nil {
		return ConnectionInfo{}, err
	}
	info := ConnectionInfo{}
	if s := asString(site["sitename"]); s != "" {
		info.Sitename = &s
	}
	if s := asString(site["username"]); s != "" {
		info.Username = &s
	}
	if id := asInt(site["userid"]); id != 0 {
		info.UserID = &id
	}
	if s := asString(site["release"]); s != "" {
		info.Release = &s
	}
	return info, nil
}
