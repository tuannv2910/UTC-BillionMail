package automation

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"billionmail-core/internal/model/entity"
	"billionmail-core/internal/service/batch_mail"
	"billionmail-core/internal/service/domains"
	"billionmail-core/internal/service/mail_service"
	"billionmail-core/internal/service/maillog_stat"
	"billionmail-core/internal/service/send_limit"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	enrollBatch  = 5000
	processBatch = 200
)

type member struct {
	Email   string `json:"email"`
	GroupId int    `json:"group_id"`
}

var running atomic.Bool

// Tick enrolls contacts for new trigger events and sends the steps that are
// due. It is called every minute; overlapping calls are skipped.
func Tick(ctx context.Context) {
	if !running.CompareAndSwap(false, true) {
		return
	}
	defer running.Store(false)
	defer func() {
		if r := recover(); r != nil {
			g.Log().Error(ctx, "automation tick panic:", r)
		}
	}()

	var rows []flowRow
	if err := g.DB().Model("automation_flows").Ctx(ctx).Where("status", FlowActive).Scan(&rows); err != nil {
		g.Log().Error(ctx, "automation: load flows failed:", err)
		return
	}
	flows := make(map[int]Flow, len(rows))
	now := time.Now().Unix()
	for _, r := range rows {
		f := r.flow()
		scanTriggers(ctx, f, now)
		flows[f.Id] = f
	}
	if len(flows) > 0 {
		processDue(ctx, flows, now)
	}
}

func enroll(ctx context.Context, flowId int, members []member, now int64) int {
	added := 0
	for _, m := range members {
		email := strings.ToLower(strings.TrimSpace(m.Email))
		if email == "" {
			continue
		}
		res, err := g.DB().Exec(ctx,
			`INSERT INTO automation_runs (flow_id, contact_email, group_id, step_index, next_run_at, status, create_time, update_time)
			 VALUES (?, ?, ?, 0, ?, ?, ?, ?) ON CONFLICT (flow_id, contact_email) DO NOTHING`,
			flowId, email, m.GroupId, now, RunWaiting, now, now)
		if err != nil {
			g.Log().Warning(ctx, "automation: enroll failed:", flowId, email, err)
			continue
		}
		if n, _ := res.RowsAffected(); n > 0 {
			added++
		}
	}
	return added
}

// scanTriggers enrolls the contacts whose trigger event happened in
// (last_scan_time, now].
func scanTriggers(ctx context.Context, f Flow, now int64) {
	from := f.LastScanTime
	if from == 0 {
		from = now
	}
	var members []member
	var err error
	switch f.TriggerType {
	case TriggerContactAdded:
		err = g.DB().Model("bm_contacts").Ctx(ctx).Fields("email, group_id").
			Where("group_id", f.TriggerGroupId).Where("active", 1).
			WhereGT("create_time", from).WhereLTE("create_time", now).
			Limit(enrollBatch).Scan(&members)
	case TriggerTagAdded:
		err = g.DB().Model("bm_contact_tags ct").Ctx(ctx).
			InnerJoin("bm_contacts c", "c.id = ct.contact_id").
			Fields("c.email AS email, c.group_id AS group_id").
			Where("ct.tag_id", f.TriggerTagId).Where("c.active", 1).
			WhereGT("ct.create_time", from).WhereLTE("ct.create_time", now).
			Limit(enrollBatch).Scan(&members)
	case TriggerOpened, TriggerClicked:
		table := "mailstat_opened"
		if f.TriggerType == TriggerClicked {
			table = "mailstat_clicked"
		}
		groupId := 0
		if v, e := g.DB().Model("email_tasks").Ctx(ctx).Where("id", f.TriggerTaskId).Value("group_id"); e == nil {
			groupId = v.Int()
		}
		var emails []struct {
			Recipient string `json:"recipient"`
		}
		err = g.DB().Model(table).Ctx(ctx).Fields("DISTINCT recipient").
			Where("campaign_id", f.TriggerTaskId).
			WhereGT("log_time", from).WhereLTE("log_time", now).
			Limit(enrollBatch).Scan(&emails)
		for _, e := range emails {
			members = append(members, member{Email: e.Recipient, GroupId: groupId})
		}
	}
	if err != nil {
		g.Log().Warning(ctx, "automation: scan trigger failed:", f.Id, err)
		return
	}
	if n := enroll(ctx, f.Id, members, now); n > 0 {
		g.Log().Info(ctx, "automation: enrolled contacts", f.Id, n)
	}
	_, _ = g.DB().Model("automation_flows").Ctx(ctx).Data(g.Map{"last_scan_time": now}).Where("id", f.Id).Update()
}

func processDue(ctx context.Context, flows map[int]Flow, now int64) {
	ids := make([]int, 0, len(flows))
	for id := range flows {
		ids = append(ids, id)
	}
	var runs []Run
	err := g.DB().Model("automation_runs").Ctx(ctx).
		Where("status", RunWaiting).WhereIn("flow_id", ids).WhereLTE("next_run_at", now).
		Order("next_run_at ASC").Limit(processBatch).Scan(&runs)
	if err != nil {
		g.Log().Error(ctx, "automation: load due runs failed:", err)
		return
	}
	senders := newSenderPool()
	defer senders.close()
	templates := map[int]*entity.EmailTemplate{}

	for _, r := range runs {
		f := flows[r.FlowId]
		env := &liveEnv{ctx: ctx, flow: f, run: r, senders: senders, templates: templates}
		st := Advance(f.Steps, RunState{
			StepIndex: r.StepIndex, NextRunAt: r.NextRunAt, Status: r.Status, SentCount: r.SentCount,
			LastSentAt: r.LastSentAt, Attempts: r.Attempts, LastError: r.LastError,
		}, time.Now().Unix(), env)
		_, err := g.DB().Model("automation_runs").Ctx(ctx).Data(g.Map{
			"step_index":   st.StepIndex,
			"next_run_at":  st.NextRunAt,
			"status":       st.Status,
			"sent_count":   st.SentCount,
			"last_sent_at": st.LastSentAt,
			"attempts":     st.Attempts,
			"last_error":   st.LastError,
			"update_time":  time.Now().Unix(),
		}).Where("id", r.Id).Update()
		if err != nil {
			g.Log().Error(ctx, "automation: save run failed:", r.Id, err)
		}
	}
}

// senderPool reuses one SMTP connection per sender address during a tick.
type senderPool struct {
	m map[string]*mail_service.EmailSender
}

func newSenderPool() *senderPool { return &senderPool{m: map[string]*mail_service.EmailSender{}} }

func (p *senderPool) get(addr string) (*mail_service.EmailSender, error) {
	if s, ok := p.m[addr]; ok {
		return s, nil
	}
	s, err := mail_service.NewEmailSenderWithLocal(addr)
	if err != nil {
		return nil, err
	}
	p.m[addr] = s
	return s, nil
}

func (p *senderPool) close() {
	for _, s := range p.m {
		s.Close()
	}
}

type liveEnv struct {
	ctx       context.Context
	flow      Flow
	run       Run
	senders   *senderPool
	templates map[int]*entity.EmailTemplate
}

// Stopped: unsubscribed in the enrolled group, or listed as an abnormal
// (bouncing) recipient.
func (e *liveEnv) Stopped() bool {
	m := g.DB().Model("bm_contacts").Ctx(e.ctx).Where("email", e.run.ContactEmail).Where("active", 0)
	if e.run.GroupId > 0 {
		m = m.Where("group_id", e.run.GroupId)
	}
	if n, err := m.Count(); err == nil && n > 0 {
		return true
	}
	n, err := g.DB().Model("abnormal_recipient").Ctx(e.ctx).Where("recipient", e.run.ContactEmail).Count()
	return err == nil && n > 0
}

func (e *liveEnv) Engaged(clicked bool, sentAt int64) bool {
	table := "mailstat_opened"
	if clicked {
		table = "mailstat_clicked"
	}
	n, err := g.DB().Model(table).Ctx(e.ctx).
		Where("campaign_id", CampaignID(e.flow.Id)).
		Where("recipient", e.run.ContactEmail).
		WhereGTE("log_time", sentAt).Count()
	return err == nil && n > 0
}

func (e *liveEnv) CanSend(addresser string) bool { return send_limit.Take(e.ctx, addresser) }

func (e *liveEnv) template(id int) (*entity.EmailTemplate, error) {
	if t, ok := e.templates[id]; ok {
		return t, nil
	}
	var t entity.EmailTemplate
	if err := g.DB().Model("email_templates").Ctx(e.ctx).Where("id", id).Scan(&t); err != nil || t.Id == 0 {
		return nil, errors.New("email template not found")
	}
	e.templates[id] = &t
	return &t, nil
}

func (e *liveEnv) Send(step Step) error {
	tpl, err := e.template(step.TemplateId)
	if err != nil {
		return err
	}
	var contact entity.Contact
	m := g.DB().Model("bm_contacts").Ctx(e.ctx).Where("email", e.run.ContactEmail)
	if e.run.GroupId > 0 {
		m = m.Where("group_id", e.run.GroupId)
	}
	_ = m.Scan(&contact)
	if contact.Email == "" {
		contact.Email = e.run.ContactEmail
		contact.GroupId = e.run.GroupId
	}
	content, subject := batch_mail.RenderForContact(e.ctx, tpl.Content, step.Subject, tpl.Id, step.Addresser, contact)

	sender, err := e.senders.get(step.Addresser)
	if err != nil {
		return err
	}
	messageID := sender.GenerateMessageID()
	tracker := maillog_stat.NewMailTracker(content, CampaignID(e.flow.Id), messageID, e.run.ContactEmail, domains.GetBaseURLBySender(step.Addresser))
	tracker.TrackLinks()
	tracker.AppendTrackingPixel()

	msg := mail_service.NewMessage(subject, tracker.GetHTML())
	msg.SetMessageID(messageID)
	if step.FullName != "" {
		msg.SetRealName(step.FullName)
	}
	return sender.Send(msg, []string{e.run.ContactEmail})
}
