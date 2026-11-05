package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	collectBatch  = 500
	deliverBatch  = 100
	queueKeepDays = 7
	httpTimeout   = 10 * time.Second
)

// Endpoint is a webhook receiver.
type Endpoint struct {
	Id         int      `json:"id"`
	Name       string   `json:"name"`
	Url        string   `json:"url"`
	Secret     string   `json:"secret"`
	Events     []string `json:"events" dc:"Empty = all events"`
	Active     int      `json:"active"`
	LastStatus int      `json:"last_status"`
	LastError  string   `json:"last_error"`
	LastSentAt int64    `json:"last_sent_at"`
	CreateTime int64    `json:"create_time"`
}

type endpointRow struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	Url        string `json:"url"`
	Secret     string `json:"secret"`
	Events     string `json:"events"`
	Active     int    `json:"active"`
	LastStatus int    `json:"last_status"`
	LastError  string `json:"last_error"`
	LastSentAt int64  `json:"last_sent_at"`
	CreateTime int64  `json:"create_time"`
}

func (r endpointRow) endpoint() Endpoint {
	ev := []string{}
	for _, e := range strings.Split(r.Events, ",") {
		if e = strings.TrimSpace(e); e != "" {
			ev = append(ev, e)
		}
	}
	return Endpoint{Id: r.Id, Name: r.Name, Url: r.Url, Secret: r.Secret, Events: ev, Active: r.Active,
		LastStatus: r.LastStatus, LastError: r.LastError, LastSentAt: r.LastSentAt, CreateTime: r.CreateTime}
}

// ListEndpoints returns every endpoint.
func ListEndpoints(ctx context.Context) ([]Endpoint, error) {
	var rows []endpointRow
	if err := g.DB().Model("webhook_endpoints").Ctx(ctx).Order("id DESC").Scan(&rows); err != nil {
		return nil, err
	}
	list := make([]Endpoint, 0, len(rows))
	for _, r := range rows {
		list = append(list, r.endpoint())
	}
	return list, nil
}

// SaveEndpoint creates (Id == 0) or updates an endpoint. An empty secret on
// create generates one; on update it keeps the current secret.
func SaveEndpoint(ctx context.Context, e Endpoint) (int, error) {
	e.Name = strings.TrimSpace(e.Name)
	e.Url = strings.TrimSpace(e.Url)
	if e.Name == "" || len([]rune(e.Name)) > 128 {
		return 0, errors.New("Name is required (at most 128 characters)")
	}
	if err := ValidateURL(e.Url); err != nil {
		return 0, err
	}
	events, err := ParseEvents(e.Events)
	if err != nil {
		return 0, err
	}
	active := 0
	if e.Active == 1 {
		active = 1
	}
	data := g.Map{
		"name":        e.Name,
		"url":         e.Url,
		"events":      strings.Join(events, ","),
		"active":      active,
		"update_time": time.Now().Unix(),
	}
	if s := strings.TrimSpace(e.Secret); s != "" {
		data["secret"] = s
	}
	if e.Id == 0 {
		if _, ok := data["secret"]; !ok {
			data["secret"] = NewSecret()
		}
		id, err := g.DB().Model("webhook_endpoints").Ctx(ctx).Data(data).InsertAndGetId()
		return int(id), err
	}
	_, err = g.DB().Model("webhook_endpoints").Ctx(ctx).Data(data).Where("id", e.Id).Update()
	return e.Id, err
}

// DeleteEndpoint removes an endpoint and its queue.
func DeleteEndpoint(ctx context.Context, id int) error {
	_, err := g.DB().Model("webhook_endpoints").Ctx(ctx).Where("id", id).Delete()
	return err
}

// Delivery is one queued or finished webhook call.
type Delivery struct {
	Id         int64  `json:"id"`
	EndpointId int    `json:"endpoint_id"`
	Event      string `json:"event"`
	Payload    string `json:"payload"`
	Attempts   int    `json:"attempts"`
	NextTryAt  int64  `json:"next_try_at"`
	Status     string `json:"status"`
	LastError  string `json:"last_error"`
	CreateTime int64  `json:"create_time"`
}

// ListDeliveries pages through the recent deliveries of an endpoint.
func ListDeliveries(ctx context.Context, endpointId int, status string, page, pageSize int) ([]Delivery, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	m := g.DB().Model("webhook_queue").Ctx(ctx).Where("endpoint_id", endpointId)
	if status != "" {
		m = m.Where("status", status)
	}
	total, err := m.Count()
	if err != nil {
		return nil, 0, err
	}
	list := make([]Delivery, 0)
	err = m.Order("id DESC").Page(page, pageSize).Scan(&list)
	return list, total, err
}

// RetryDelivery queues a delivery again right away.
func RetryDelivery(ctx context.Context, id int64) error {
	_, err := g.DB().Model("webhook_queue").Ctx(ctx).Data(g.Map{
		"status": "pending", "attempts": 0, "next_try_at": 0,
	}).Where("id", id).Update()
	return err
}

var client = &http.Client{Timeout: httpTimeout}

// post sends one signed request and returns the HTTP status.
func post(ctx context.Context, url, secret, event string, body []byte) (int, error) {
	ts := time.Now().Unix()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "BillionMail-Webhook/1.0")
	req.Header.Set("X-BillionMail-Event", event)
	req.Header.Set("X-BillionMail-Timestamp", fmt.Sprint(ts))
	req.Header.Set("X-BillionMail-Signature", Sign(secret, ts, body))
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

func envelope(event string, data g.Map) []byte {
	b, _ := json.Marshal(g.Map{"event": event, "time": time.Now().Unix(), "data": data})
	return b
}

func recordResult(ctx context.Context, endpointId, status int, err error) {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	_, _ = g.DB().Model("webhook_endpoints").Ctx(ctx).Data(g.Map{
		"last_status": status, "last_error": msg, "last_sent_at": time.Now().Unix(),
	}).Where("id", endpointId).Update()
}

// TestEndpoint sends a test event immediately.
func TestEndpoint(ctx context.Context, id int) (int, error) {
	var r endpointRow
	if err := g.DB().Model("webhook_endpoints").Ctx(ctx).Where("id", id).Scan(&r); err != nil || r.Id == 0 {
		return 0, errors.New("Webhook not found")
	}
	status, err := post(ctx, r.Url, r.Secret, EventTest, envelope(EventTest, g.Map{"message": "Test event from BillionMail"}))
	recordResult(ctx, r.Id, status, err)
	return status, err
}

// source describes one statistics table polled for events.
type source struct {
	name   string
	query  string // rows with cursor > ?, ordered by cursor, must select "cursor"
	maxSQL string
	event  func(row g.Map) string
}

var sources = []source{
	{
		name: "opened",
		query: `SELECT id AS cursor, campaign_id, recipient, message_id, log_time FROM mailstat_opened
			WHERE id > ? ORDER BY id LIMIT ?`,
		maxSQL: `SELECT COALESCE(MAX(id), 0) FROM mailstat_opened`,
		event:  func(g.Map) string { return EventOpened },
	},
	{
		name: "clicked",
		query: `SELECT id AS cursor, campaign_id, recipient, url, message_id, log_time FROM mailstat_clicked
			WHERE id > ? ORDER BY id LIMIT ?`,
		maxSQL: `SELECT COALESCE(MAX(id), 0) FROM mailstat_clicked`,
		event:  func(g.Map) string { return EventClicked },
	},
	{
		name: "complaints",
		query: `SELECT id AS cursor, recipient, postfix_message_id, log_time FROM mailstat_complaints
			WHERE id > ? ORDER BY id LIMIT ?`,
		maxSQL: `SELECT COALESCE(MAX(id), 0) FROM mailstat_complaints`,
		event:  func(g.Map) string { return EventComplained },
	},
	{
		name: "unsubscribe",
		query: `SELECT id AS cursor, email AS recipient, group_id, task_id, unsubscribe_time AS log_time FROM unsubscribe_records
			WHERE id > ? ORDER BY id LIMIT ?`,
		maxSQL: `SELECT COALESCE(MAX(id), 0) FROM unsubscribe_records`,
		event:  func(g.Map) string { return EventUnsubscribed },
	},
	{
		name: "send",
		query: `SELECT s.log_time_millis AS cursor, s.postfix_message_id, s.recipient, s.status, s.dsn, s.description,
				s.log_time, COALESCE(se.sender, '') AS sender, COALESCE(mi.message_id, '') AS message_id
			FROM mailstat_send_mails s
			LEFT JOIN mailstat_senders se ON se.postfix_message_id = s.postfix_message_id
			LEFT JOIN mailstat_message_ids mi ON mi.postfix_message_id = s.postfix_message_id
			WHERE s.log_time_millis > ? ORDER BY s.log_time_millis LIMIT ?`,
		maxSQL: `SELECT COALESCE(MAX(log_time_millis), 0) FROM mailstat_send_mails`,
		event:  func(r g.Map) string { return SendStatusEvent(fmt.Sprint(r["status"])) },
	},
	{
		name: "receive",
		query: `SELECT log_time_millis AS cursor, postfix_message_id, recipient, status, log_time FROM mailstat_receive_mails
			WHERE log_time_millis > ? ORDER BY log_time_millis LIMIT ?`,
		maxSQL: `SELECT COALESCE(MAX(log_time_millis), 0) FROM mailstat_receive_mails`,
		event:  func(r g.Map) string { return EventReceived },
	},
}

func cursorOf(ctx context.Context, s source) (int64, bool) {
	v, err := g.DB().Model("webhook_cursor").Ctx(ctx).Where("name", s.name).Value("last_id")
	if err != nil {
		return 0, false
	}
	if v.IsNil() {
		return 0, false
	}
	return v.Int64(), true
}

func saveCursor(ctx context.Context, name string, last int64) {
	_, _ = g.DB().Exec(ctx, `INSERT INTO webhook_cursor (name, last_id) VALUES (?, ?)
		ON CONFLICT (name) DO UPDATE SET last_id = EXCLUDED.last_id`, name, last)
}

func fastForward(ctx context.Context, s source) {
	v, err := g.DB().GetValue(ctx, s.maxSQL)
	if err == nil {
		saveCursor(ctx, s.name, v.Int64())
	}
}

// collect turns new statistics rows into queued deliveries.
func collect(ctx context.Context) {
	var rows []endpointRow
	if err := g.DB().Model("webhook_endpoints").Ctx(ctx).Where("active", 1).Scan(&rows); err != nil {
		return
	}
	for _, s := range sources {
		last, ok := cursorOf(ctx, s)
		// Without receivers (or on the first run) skip history instead of
		// queueing a backlog.
		if !ok || len(rows) == 0 {
			fastForward(ctx, s)
			continue
		}
		res, err := g.DB().GetAll(ctx, s.query, last, collectBatch)
		if err != nil {
			g.Log().Warning(ctx, "webhook: collect failed:", s.name, err)
			continue
		}
		now := time.Now().Unix()
		for _, rec := range res {
			row := rec.Map()
			cursor := rec["cursor"].Int64()
			delete(row, "cursor")
			if cursor > last {
				last = cursor
			}
			event := s.event(row)
			if event == "" {
				continue
			}
			body := string(envelope(event, row))
			for _, ep := range rows {
				if !Subscribed(ep.Events, event) {
					continue
				}
				_, err := g.DB().Model("webhook_queue").Ctx(ctx).Data(g.Map{
					"endpoint_id": ep.Id, "event": event, "payload": body,
					"status": "pending", "next_try_at": now, "create_time": now,
				}).Insert()
				if err != nil {
					g.Log().Warning(ctx, "webhook: enqueue failed:", err)
				}
			}
		}
		saveCursor(ctx, s.name, last)
	}
}

// deliver posts the due deliveries.
func deliver(ctx context.Context) {
	var due []struct {
		Delivery
		Url    string `json:"url"`
		Secret string `json:"secret"`
	}
	err := g.DB().Model("webhook_queue q").Ctx(ctx).
		InnerJoin("webhook_endpoints e", "e.id = q.endpoint_id").
		Fields("q.*, e.url, e.secret").
		Where("q.status", "pending").Where("e.active", 1).WhereLTE("q.next_try_at", time.Now().Unix()).
		Order("q.id ASC").Limit(deliverBatch).Scan(&due)
	if err != nil {
		g.Log().Warning(ctx, "webhook: load queue failed:", err)
		return
	}
	for _, d := range due {
		status, err := post(ctx, d.Url, d.Secret, d.Event, []byte(d.Payload))
		recordResult(ctx, d.EndpointId, status, err)
		data := g.Map{"attempts": d.Attempts + 1}
		if err == nil {
			data["status"] = "sent"
			data["last_error"] = ""
		} else if wait, retry := NextRetry(d.Attempts + 1); retry {
			data["next_try_at"] = time.Now().Unix() + wait
			data["last_error"] = err.Error()
		} else {
			data["status"] = "failed"
			data["last_error"] = err.Error()
		}
		_, _ = g.DB().Model("webhook_queue").Ctx(ctx).Data(data).Where("id", d.Id).Update()
	}
}

// Prune drops deliveries older than a week.
func Prune(ctx context.Context) {
	_, _ = g.DB().Model("webhook_queue").Ctx(ctx).
		WhereLT("create_time", time.Now().Add(-queueKeepDays*24*time.Hour).Unix()).Delete()
}

var running atomic.Bool

// Tick collects new events and delivers due webhooks.
func Tick(ctx context.Context) {
	if !running.CompareAndSwap(false, true) {
		return
	}
	defer running.Store(false)
	defer func() {
		if r := recover(); r != nil {
			g.Log().Error(ctx, "webhook tick panic:", r)
		}
	}()
	collect(ctx)
	deliver(ctx)
}
