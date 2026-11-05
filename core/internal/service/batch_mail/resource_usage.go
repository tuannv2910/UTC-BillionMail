package batch_mail

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
)

// TaskProcessCompleted is the task_process value of a finished campaign.
const TaskProcessCompleted = 2

// UnfinishedTasksUsingTemplate returns the names of campaigns that have not finished yet
// and still send with the given template. Deleting the template would leave them stuck.
func UnfinishedTasksUsingTemplate(ctx context.Context, templateId int) ([]string, error) {
	return unfinishedTasksWhere(ctx, "template_id", templateId)
}

// UnfinishedTasksUsingGroup returns the names of unfinished campaigns that target the group.
func UnfinishedTasksUsingGroup(ctx context.Context, groupId int) ([]string, error) {
	return unfinishedTasksWhere(ctx, "group_id", groupId)
}

func unfinishedTasksWhere(ctx context.Context, column string, id int) ([]string, error) {
	var rows []struct {
		TaskName string `json:"task_name"`
		Subject  string `json:"subject"`
	}
	err := g.DB().Model("email_tasks").Ctx(ctx).
		Fields("task_name, subject").
		Where(column, id).
		WhereNot("task_process", TaskProcessCompleted).
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, r := range rows {
		names = append(names, TaskDisplayName(r.TaskName, r.Subject))
	}
	return names, nil
}

// TaskDisplayName returns what the UI shows for a campaign: its subject, or the generated
// task name when the subject is empty.
func TaskDisplayName(taskName, subject string) string {
	if s := strings.TrimSpace(subject); s != "" {
		return s
	}
	return taskName
}

// ClampStartTime turns a start time in the past ("send now", or a browser clock that runs late)
// into the server time, so the stored send time matches when the campaign was really queued.
func ClampStartTime(startTime, now int64) int64 {
	if startTime < now {
		return now
	}
	return startTime
}

// JoinTaskNames lists at most three campaign names for an error message.
func JoinTaskNames(names []string) string {
	const max = 3
	if len(names) <= max {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:max], ", ") + ", ..."
}

// TemplateExists reports whether the email template still exists.
func TemplateExists(ctx context.Context, templateId int) bool {
	count, err := g.DB().Model("email_templates").Ctx(ctx).Where("id", templateId).Count()
	// on a database error let the executor decide, do not block the user
	return err != nil || count > 0
}

// RequeueTask clears the pause flag of a campaign that has not started yet,
// so the scheduler picks it up again at its start time.
func RequeueTask(ctx context.Context, taskId int) error {
	_, err := g.DB().Model("email_tasks").Ctx(ctx).
		Where("id", taskId).
		Data(g.Map{"pause": 0, "task_process": 0}).
		Update()
	return err
}

// SuspendTask pauses a campaign that cannot run (for example its template was deleted)
// so the scheduler stops retrying it every few seconds. The reason goes to the error log once.
func SuspendTask(ctx context.Context, taskId int, reason string) error {
	g.Log().Errorf(ctx, "task %d suspended: %s", taskId, reason)
	_, err := g.DB().Model("email_tasks").Ctx(ctx).
		Where("id", taskId).
		Data(g.Map{"pause": 1, "task_process": 3}).
		Update()
	return err
}

// GetTemplateNamesByIds maps template id to template name for the templates that still exist.
func GetTemplateNamesByIds(ctx context.Context, ids []int) (map[int]string, error) {
	names := make(map[int]string, len(ids))
	if len(ids) == 0 {
		return names, nil
	}
	var rows []struct {
		Id       int    `json:"id"`
		TempName string `json:"temp_name"`
	}
	err := g.DB().Model("email_templates").Ctx(ctx).
		Fields("id, temp_name").
		WhereIn("id", ids).
		Scan(&rows)
	if err != nil {
		return names, err
	}
	for _, r := range rows {
		names[r.Id] = r.TempName
	}
	return names, nil
}
