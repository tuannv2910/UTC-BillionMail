package automation

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

// An automation flow enrolls contacts when a trigger fires and walks each of
// them through a linear list of steps: wait, then send a template, optionally
// only when the previous email of the flow was (not) opened or clicked.

const (
	TriggerContactAdded = "contact_added" // a contact joins a group
	TriggerTagAdded     = "tag_added"     // a tag is added to a contact
	TriggerOpened       = "opened"        // a contact opens a campaign
	TriggerClicked      = "clicked"       // a contact clicks a link in a campaign

	StepWait = "wait"
	StepSend = "send"

	CondNone       = ""
	CondOpened     = "opened"
	CondNotOpened  = "not_opened"
	CondClicked    = "clicked"
	CondNotClicked = "not_clicked"

	RunWaiting = "waiting"
	RunDone    = "done"
	RunStopped = "stopped"
	RunFailed  = "failed"

	FlowPaused = 0
	FlowActive = 1

	// CampaignBase offsets flow ids in tracking links so automation opens and
	// clicks never collide with campaigns (task ids) or the send API (+1e9).
	CampaignBase = 1_500_000_000

	maxSteps       = 20
	maxWaitMinutes = 365 * 24 * 60
	maxAttempts    = 3
	retryDelay     = 15 * 60
	limitDelay     = 10 * 60
)

// CampaignID is the tracking campaign id of a flow.
func CampaignID(flowId int) int { return CampaignBase + flowId }

// Step is one step of a flow.
type Step struct {
	Type        string `json:"type" dc:"wait | send"`
	WaitMinutes int    `json:"wait_minutes,omitempty" dc:"wait: delay before the next step"`
	TemplateId  int    `json:"template_id,omitempty" dc:"send: email template"`
	Subject     string `json:"subject,omitempty" dc:"send: subject (supports template variables)"`
	Addresser   string `json:"addresser,omitempty" dc:"send: sender mailbox"`
	FullName    string `json:"full_name,omitempty" dc:"send: sender display name"`
	Condition   string `json:"condition,omitempty" dc:"send: '', opened, not_opened, clicked, not_clicked (previous email of this flow)"`
}

// Flow is an automation flow.
type Flow struct {
	Id             int    `json:"id"`
	Name           string `json:"name"`
	Status         int    `json:"status" dc:"0 paused, 1 active"`
	TriggerType    string `json:"trigger_type"`
	TriggerGroupId int    `json:"trigger_group_id"`
	TriggerTagId   int    `json:"trigger_tag_id"`
	TriggerTaskId  int    `json:"trigger_task_id"`
	Steps          []Step `json:"steps"`
	LastScanTime   int64  `json:"last_scan_time"`
	CreateTime     int64  `json:"create_time"`
	UpdateTime     int64  `json:"update_time"`
}

// ParseSteps decodes the stored step list.
func ParseSteps(raw string) []Step {
	var steps []Step
	if err := json.Unmarshal([]byte(raw), &steps); err != nil || steps == nil {
		return []Step{}
	}
	return steps
}

// Validate checks a flow before it is saved and normalises its fields.
func (f *Flow) Validate() error {
	f.Name = strings.TrimSpace(f.Name)
	if f.Name == "" || len([]rune(f.Name)) > 128 {
		return errors.New("Name is required (at most 128 characters)")
	}
	switch f.TriggerType {
	case TriggerContactAdded:
		if f.TriggerGroupId <= 0 {
			return errors.New("Select the contact group that starts the flow")
		}
	case TriggerTagAdded:
		if f.TriggerTagId <= 0 {
			return errors.New("Select the tag that starts the flow")
		}
	case TriggerOpened, TriggerClicked:
		if f.TriggerTaskId <= 0 {
			return errors.New("Select the campaign that starts the flow")
		}
	default:
		return errors.New("Unknown trigger")
	}
	if len(f.Steps) == 0 {
		return errors.New("Add at least one step")
	}
	if len(f.Steps) > maxSteps {
		return fmt.Errorf("A flow can have at most %d steps", maxSteps)
	}
	sends := 0
	for i := range f.Steps {
		s := &f.Steps[i]
		n := i + 1
		switch s.Type {
		case StepWait:
			if s.WaitMinutes < 1 || s.WaitMinutes > maxWaitMinutes {
				return fmt.Errorf("Step %d: the wait must be between 1 minute and 365 days", n)
			}
			*s = Step{Type: StepWait, WaitMinutes: s.WaitMinutes}
		case StepSend:
			s.Subject = strings.TrimSpace(s.Subject)
			s.Addresser = strings.TrimSpace(s.Addresser)
			s.FullName = strings.TrimSpace(s.FullName)
			if s.TemplateId <= 0 {
				return fmt.Errorf("Step %d: select an email template", n)
			}
			if s.Subject == "" {
				return fmt.Errorf("Step %d: the subject is required", n)
			}
			if _, err := mail.ParseAddress(s.Addresser); err != nil {
				return fmt.Errorf("Step %d: select a valid sender", n)
			}
			switch s.Condition {
			case CondNone, CondOpened, CondNotOpened, CondClicked, CondNotClicked:
			default:
				return fmt.Errorf("Step %d: unknown condition", n)
			}
			if s.Condition != CondNone && sends == 0 {
				return fmt.Errorf("Step %d: a condition needs an earlier email in the flow", n)
			}
			s.WaitMinutes = 0
			sends++
		default:
			return fmt.Errorf("Step %d: unknown step type", n)
		}
	}
	if sends == 0 {
		return errors.New("Add at least one send step")
	}
	return nil
}

// RunState is the progress of one contact through a flow.
type RunState struct {
	StepIndex  int
	NextRunAt  int64
	Status     string
	SentCount  int
	LastSentAt int64
	Attempts   int
	LastError  string
}

// Env gives Advance access to the outside world.
type Env interface {
	// Stopped reports whether the contact left (unsubscribed or bounced).
	Stopped() bool
	// Engaged reports whether the contact opened (or clicked) the flow's
	// email sent at sentAt.
	Engaged(clicked bool, sentAt int64) bool
	// CanSend reserves sending capacity for the sender's domain.
	CanSend(addresser string) bool
	// Send delivers the email of a send step.
	Send(step Step) error
}

// ConditionMet evaluates a send step's condition.
func ConditionMet(cond string, env Env, lastSentAt int64) bool {
	switch cond {
	case CondOpened:
		return env.Engaged(false, lastSentAt)
	case CondNotOpened:
		return !env.Engaged(false, lastSentAt)
	case CondClicked:
		return env.Engaged(true, lastSentAt)
	case CondNotClicked:
		return !env.Engaged(true, lastSentAt)
	}
	return true
}

// Advance runs the steps that are due and returns the new state. It stops at
// the next wait, at a send that must be retried, or at the end of the flow.
func Advance(steps []Step, st RunState, now int64, env Env) RunState {
	if env.Stopped() {
		st.Status = RunStopped
		return st
	}
	for st.StepIndex < len(steps) {
		s := steps[st.StepIndex]
		switch s.Type {
		case StepWait:
			st.StepIndex++
			st.NextRunAt = now + int64(s.WaitMinutes)*60
			if st.StepIndex >= len(steps) {
				st.Status = RunDone
			}
			return st
		case StepSend:
			if !ConditionMet(s.Condition, env, st.LastSentAt) {
				st.StepIndex++
				continue
			}
			if !env.CanSend(s.Addresser) {
				st.NextRunAt = now + limitDelay
				return st
			}
			if err := env.Send(s); err != nil {
				st.Attempts++
				st.LastError = err.Error()
				if st.Attempts >= maxAttempts {
					st.Status = RunFailed
				} else {
					st.NextRunAt = now + retryDelay
				}
				return st
			}
			st.SentCount++
			st.LastSentAt = now
			st.Attempts = 0
			st.LastError = ""
			st.StepIndex++
		default:
			st.StepIndex++
		}
	}
	st.Status = RunDone
	return st
}
