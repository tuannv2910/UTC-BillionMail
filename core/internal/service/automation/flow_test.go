package automation

import (
	"errors"
	"testing"
)

type fakeEnv struct {
	stopped  bool
	opened   bool
	clicked  bool
	canSend  bool
	sendErr  error
	sent     []Step
	engagedQ []int64
}

func (e *fakeEnv) Stopped() bool { return e.stopped }
func (e *fakeEnv) Engaged(clicked bool, at int64) bool {
	e.engagedQ = append(e.engagedQ, at)
	if clicked {
		return e.clicked
	}
	return e.opened
}
func (e *fakeEnv) CanSend(string) bool { return e.canSend }
func (e *fakeEnv) Send(s Step) error {
	if e.sendErr != nil {
		return e.sendErr
	}
	e.sent = append(e.sent, s)
	return nil
}

func send(tpl int, cond string) Step {
	return Step{Type: StepSend, TemplateId: tpl, Subject: "Hi", Addresser: "news@example.com", Condition: cond}
}

func wait(min int) Step { return Step{Type: StepWait, WaitMinutes: min} }

func TestAdvanceWelcomeSequence(t *testing.T) {
	steps := []Step{send(1, ""), wait(60), send(2, CondNotOpened), send(3, CondOpened)}
	env := &fakeEnv{canSend: true}
	st := Advance(steps, RunState{Status: RunWaiting}, 1000, env)
	if st.StepIndex != 2 || st.NextRunAt != 1000+3600 || st.Status != RunWaiting || st.SentCount != 1 || st.LastSentAt != 1000 {
		t.Fatalf("after first tick: %+v", st)
	}
	// Contact did not open the first email: only template 2 is sent.
	st = Advance(steps, st, 5000, env)
	if st.Status != RunDone || st.SentCount != 2 {
		t.Fatalf("after second tick: %+v", st)
	}
	if len(env.sent) != 2 || env.sent[1].TemplateId != 2 {
		t.Fatalf("wrong emails sent: %+v", env.sent)
	}
	if env.engagedQ[0] != 1000 {
		t.Fatalf("condition must look at the previous email, got %v", env.engagedQ)
	}
}

func TestAdvanceStopsWhenContactLeft(t *testing.T) {
	env := &fakeEnv{stopped: true, canSend: true}
	st := Advance([]Step{send(1, "")}, RunState{Status: RunWaiting}, 1, env)
	if st.Status != RunStopped || len(env.sent) != 0 {
		t.Fatalf("unsubscribed contact got mail: %+v", st)
	}
}

func TestAdvanceLimitAndRetry(t *testing.T) {
	steps := []Step{send(1, "")}
	env := &fakeEnv{canSend: false}
	st := Advance(steps, RunState{Status: RunWaiting}, 100, env)
	if st.StepIndex != 0 || st.NextRunAt != 100+limitDelay || st.Status != RunWaiting {
		t.Fatalf("domain limit must postpone the same step: %+v", st)
	}

	env = &fakeEnv{canSend: true, sendErr: errors.New("smtp down")}
	for i := 1; i <= maxAttempts; i++ {
		st = Advance(steps, st, 200, env)
		if st.Attempts != i {
			t.Fatalf("attempt %d not counted: %+v", i, st)
		}
	}
	if st.Status != RunFailed || st.LastError != "smtp down" {
		t.Fatalf("run must fail after %d attempts: %+v", maxAttempts, st)
	}
}

func TestValidate(t *testing.T) {
	ok := Flow{Name: " Welcome ", TriggerType: TriggerContactAdded, TriggerGroupId: 1,
		Steps: []Step{send(1, ""), {Type: StepWait, WaitMinutes: 10, TemplateId: 9}, send(2, CondClicked)}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid flow rejected: %v", err)
	}
	if ok.Name != "Welcome" || ok.Steps[1].TemplateId != 0 {
		t.Fatalf("flow not normalised: %+v", ok)
	}

	bad := []Flow{
		{Name: "", TriggerType: TriggerContactAdded, TriggerGroupId: 1, Steps: []Step{send(1, "")}},
		{Name: "x", TriggerType: "nope", Steps: []Step{send(1, "")}},
		{Name: "x", TriggerType: TriggerTagAdded, Steps: []Step{send(1, "")}},
		{Name: "x", TriggerType: TriggerOpened, TriggerTaskId: 1, Steps: []Step{wait(5)}},
		{Name: "x", TriggerType: TriggerOpened, TriggerTaskId: 1, Steps: []Step{send(1, CondOpened)}},
		{Name: "x", TriggerType: TriggerOpened, TriggerTaskId: 1, Steps: []Step{wait(0), send(1, "")}},
		{Name: "x", TriggerType: TriggerOpened, TriggerTaskId: 1, Steps: []Step{{Type: StepSend, TemplateId: 1, Subject: "s", Addresser: "bad"}}},
	}
	for i, f := range bad {
		if f.Validate() == nil {
			t.Errorf("case %d: invalid flow accepted", i)
		}
	}
}

func TestParseSteps(t *testing.T) {
	if got := ParseSteps("not json"); len(got) != 0 {
		t.Fatal("bad json must give no steps")
	}
	got := ParseSteps(`[{"type":"wait","wait_minutes":5}]`)
	if len(got) != 1 || got[0].WaitMinutes != 5 {
		t.Fatalf("steps not decoded: %+v", got)
	}
}
