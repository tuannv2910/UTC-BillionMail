package automation

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type flowRow struct {
	Id             int    `json:"id"`
	Name           string `json:"name"`
	Status         int    `json:"status"`
	TriggerType    string `json:"trigger_type"`
	TriggerGroupId int    `json:"trigger_group_id"`
	TriggerTagId   int    `json:"trigger_tag_id"`
	TriggerTaskId  int    `json:"trigger_task_id"`
	Steps          string `json:"steps"`
	LastScanTime   int64  `json:"last_scan_time"`
	CreateTime     int64  `json:"create_time"`
	UpdateTime     int64  `json:"update_time"`
}

func (r flowRow) flow() Flow {
	return Flow{
		Id: r.Id, Name: r.Name, Status: r.Status, TriggerType: r.TriggerType,
		TriggerGroupId: r.TriggerGroupId, TriggerTagId: r.TriggerTagId, TriggerTaskId: r.TriggerTaskId,
		Steps: ParseSteps(r.Steps), LastScanTime: r.LastScanTime, CreateTime: r.CreateTime, UpdateTime: r.UpdateTime,
	}
}

// FlowStats counts the contacts of a flow by run status.
type FlowStats struct {
	Waiting int `json:"waiting"`
	Done    int `json:"done"`
	Stopped int `json:"stopped"`
	Failed  int `json:"failed"`
	Sent    int `json:"sent"`
}

// FlowWithStats is a flow as listed in the UI.
type FlowWithStats struct {
	Flow
	Stats FlowStats `json:"stats"`
}

// ListFlows returns every flow with its run counters.
func ListFlows(ctx context.Context) ([]FlowWithStats, error) {
	var rows []flowRow
	if err := g.DB().Model("automation_flows").Ctx(ctx).Order("id DESC").Scan(&rows); err != nil {
		return nil, err
	}
	var counts []struct {
		FlowId int    `json:"flow_id"`
		Status string `json:"status"`
		Total  int    `json:"total"`
		Sent   int    `json:"sent"`
	}
	err := g.DB().Model("automation_runs").Ctx(ctx).
		Fields("flow_id, status, COUNT(*) AS total, COALESCE(SUM(sent_count), 0) AS sent").
		Group("flow_id, status").Scan(&counts)
	if err != nil {
		return nil, err
	}
	stats := map[int]*FlowStats{}
	for _, c := range counts {
		s := stats[c.FlowId]
		if s == nil {
			s = &FlowStats{}
			stats[c.FlowId] = s
		}
		s.Sent += c.Sent
		switch c.Status {
		case RunWaiting:
			s.Waiting += c.Total
		case RunDone:
			s.Done += c.Total
		case RunStopped:
			s.Stopped += c.Total
		case RunFailed:
			s.Failed += c.Total
		}
	}
	list := make([]FlowWithStats, 0, len(rows))
	for _, r := range rows {
		item := FlowWithStats{Flow: r.flow()}
		if s := stats[r.Id]; s != nil {
			item.Stats = *s
		}
		list = append(list, item)
	}
	return list, nil
}

// GetFlow loads one flow.
func GetFlow(ctx context.Context, id int) (*Flow, error) {
	var r flowRow
	if err := g.DB().Model("automation_flows").Ctx(ctx).Where("id", id).Scan(&r); err != nil || r.Id == 0 {
		return nil, errors.New("Automation flow not found")
	}
	f := r.flow()
	return &f, nil
}

// SaveFlow creates (Id == 0) or updates a flow and returns its id.
func SaveFlow(ctx context.Context, f Flow) (int, error) {
	if err := f.Validate(); err != nil {
		return 0, err
	}
	steps, _ := json.Marshal(f.Steps)
	now := time.Now().Unix()
	data := g.Map{
		"name":             f.Name,
		"trigger_type":     f.TriggerType,
		"trigger_group_id": f.TriggerGroupId,
		"trigger_tag_id":   f.TriggerTagId,
		"trigger_task_id":  f.TriggerTaskId,
		"steps":            string(steps),
		"update_time":      now,
	}
	if f.Id == 0 {
		data["status"] = FlowPaused
		data["create_time"] = now
		id, err := g.DB().Model("automation_flows").Ctx(ctx).Data(data).InsertAndGetId()
		return int(id), err
	}
	old, err := GetFlow(ctx, f.Id)
	if err != nil {
		return 0, err
	}
	// A new trigger only counts events from now on.
	if old.TriggerType != f.TriggerType || old.TriggerGroupId != f.TriggerGroupId ||
		old.TriggerTagId != f.TriggerTagId || old.TriggerTaskId != f.TriggerTaskId {
		data["last_scan_time"] = now
	}
	_, err = g.DB().Model("automation_flows").Ctx(ctx).Data(data).Where("id", f.Id).Update()
	return f.Id, err
}

// SetFlowStatus activates or pauses a flow. Paused flows neither enroll
// contacts nor send; waiting contacts continue when the flow is resumed.
func SetFlowStatus(ctx context.Context, id, status int) error {
	f, err := GetFlow(ctx, id)
	if err != nil {
		return err
	}
	data := g.Map{"status": FlowPaused, "update_time": time.Now().Unix()}
	if status == FlowActive {
		data["status"] = FlowActive
		if f.LastScanTime == 0 {
			// Only events after the first activation start the flow.
			data["last_scan_time"] = time.Now().Unix()
		}
	}
	_, err = g.DB().Model("automation_flows").Ctx(ctx).Data(data).Where("id", id).Update()
	return err
}

// DeleteFlow removes a flow and its runs.
func DeleteFlow(ctx context.Context, id int) error {
	_, err := g.DB().Model("automation_flows").Ctx(ctx).Where("id", id).Delete()
	return err
}

// Run is one contact in a flow, as listed in the UI.
type Run struct {
	Id           int64  `json:"id"`
	FlowId       int    `json:"flow_id"`
	ContactEmail string `json:"contact_email"`
	GroupId      int    `json:"group_id"`
	StepIndex    int    `json:"step_index"`
	NextRunAt    int64  `json:"next_run_at"`
	Status       string `json:"status"`
	SentCount    int    `json:"sent_count"`
	LastSentAt   int64  `json:"last_sent_at"`
	Attempts     int    `json:"attempts"`
	LastError    string `json:"last_error"`
	CreateTime   int64  `json:"create_time"`
	UpdateTime   int64  `json:"update_time"`
}

// ListRuns pages through the contacts of a flow.
func ListRuns(ctx context.Context, flowId int, status, keyword string, page, pageSize int) ([]Run, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	m := g.DB().Model("automation_runs").Ctx(ctx).Where("flow_id", flowId)
	if status != "" {
		m = m.Where("status", status)
	}
	if keyword != "" {
		m = m.WhereLike("contact_email", "%"+keyword+"%")
	}
	total, err := m.Count()
	if err != nil {
		return nil, 0, err
	}
	list := make([]Run, 0)
	err = m.Order("id DESC").Page(page, pageSize).Scan(&list)
	return list, total, err
}

// EnrollExisting adds the current members of the trigger group or tag (for
// contact_added / tag_added flows). Contacts already in the flow are skipped.
func EnrollExisting(ctx context.Context, id int) (int, error) {
	f, err := GetFlow(ctx, id)
	if err != nil {
		return 0, err
	}
	var members []member
	switch f.TriggerType {
	case TriggerContactAdded:
		err = g.DB().Model("bm_contacts").Ctx(ctx).Fields("email, group_id").
			Where("group_id", f.TriggerGroupId).Where("active", 1).Scan(&members)
	case TriggerTagAdded:
		err = g.DB().Model("bm_contact_tags ct").Ctx(ctx).
			InnerJoin("bm_contacts c", "c.id = ct.contact_id").
			Fields("c.email AS email, c.group_id AS group_id").
			Where("ct.tag_id", f.TriggerTagId).Where("c.active", 1).Scan(&members)
	default:
		return 0, errors.New("Only group and tag flows can enroll existing contacts")
	}
	if err != nil {
		return 0, err
	}
	return enroll(ctx, f.Id, members, time.Now().Unix()), nil
}
