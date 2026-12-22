package session

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kumoSleeping/iridium/internal/api"
	"github.com/kumoSleeping/iridium/internal/config"
	"github.com/kumoSleeping/iridium/internal/store"
)

// again closes the manager, as the daemon goes (the holders and agents stay), and starts a new
// one on the same state.
func (r *rig) again() {
	r.t.Helper()
	r.m.Close()
	r.start(r.options())
}

// An ask open when the daemon goes is open after it comes back: the agent says so when it is
// asked again (Claude: initialize's pending_permission_requests), and answering its card ends
// the turn.
func TestAskAfterRestart(t *testing.T) {
	t.Parallel()
	r := newRig(t, nil)
	id, err := r.m.Create(context.Background(), api.NewSession{Cwd: r.cwd, Text: "please ASK"}, "网页")
	if err != nil {
		t.Fatal(err)
	}
	r.waitState(id, "the ask", func(s *api.SessionState) bool { return s.Status == api.StatusWaiting })
	r.again()
	// Past the replayed output and the new handshake both.
	time.Sleep(300 * time.Millisecond)
	s := r.waitState(id, "the ask again", func(s *api.SessionState) bool { return s.Live && len(s.Asks) == 1 })
	if s.Status != api.StatusWaiting || s.Asks[0].Card == nil || s.Asks[0].Card.Kind != "permission" {
		t.Fatalf("after the restart: %+v", s)
	}
	if err := r.m.AnswerCard(context.Background(), api.CardAnswer{Card: s.Asks[0].Card.ID, Option: OptionAllow}); err != nil {
		t.Fatal(err)
	}
	s = r.waitState(id, "the reply", func(s *api.SessionState) bool {
		return s.Last != nil && s.Last.Text == "ok: please ASK" && s.Status == api.StatusIdle
	})
	if len(s.Asks) != 0 {
		t.Errorf("asks after the answer: %+v", s.Asks)
	}
}

// The context and the quota as last read come back after a restart, with their age: for a
// session whose agent was stopped, and for one taken up running.
func TestContextAndQuotaAfterRestart(t *testing.T) {
	t.Parallel()
	r := newRig(t, nil)
	stopped, _ := r.m.Create(context.Background(), api.NewSession{Cwd: r.cwd, Text: "one"}, "网页")
	running, _ := r.m.Create(context.Background(), api.NewSession{Cwd: r.cwd, Text: "two"}, "网页")
	for _, id := range []string{stopped, running} {
		r.waitState(id, "the context", func(s *api.SessionState) bool {
			return s.Context != nil && s.Context.Max == 1000 && s.Status == api.StatusIdle
		})
	}
	waitFor(t, "the quota", func() bool {
		q := r.m.Quota()
		return len(q.Agents) == 1 && len(q.Agents[0].Windows) == 1 && q.Agents[0].Live
	})
	before := r.m.Quota().Agents[0]
	ctxAt, _ := r.m.State(stopped)
	if err := r.m.Stop(context.Background(), stopped); err != nil {
		t.Fatal(err)
	}
	r.waitState(stopped, "stopped", func(s *api.SessionState) bool { return !s.Live })
	r.waitState(running, "running", func(s *api.SessionState) bool { return s.Live })
	// The running one's agent stops meanwhile too: no process of the account, the quota not live.
	r.m.Close()
	if err := r.l.Stop(context.Background(), "iridium-test-"+running); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the agent gone", func() bool { st, _ := r.l.State(context.Background(), "iridium-test-"+running); return !st.Exists })
	r.start(r.options())

	for _, id := range []string{stopped, running} {
		s, err := r.m.State(id)
		if err != nil {
			t.Fatal(err)
		}
		if s.Live || s.Context == nil || s.Context.Used != 100 || s.Context.Max != 1000 || s.Context.At == 0 {
			t.Fatalf("%s: state's context after the restart: live %v %+v", id, s.Live, s.Context)
		}
		var c api.Context
		if err := json.Unmarshal(r.hub.Get("context:"+id), &c); err != nil || c.Used != 100 || len(c.Categories) == 0 || c.At == 0 {
			t.Fatalf("%s: context:<id> after the restart: %s", id, r.hub.Get("context:"+id))
		}
	}
	if s, _ := r.m.State(stopped); s.Context.At != ctxAt.Context.At {
		t.Errorf("the context's age is lost: %d, was %d", s.Context.At, ctxAt.Context.At)
	}
	q := r.m.Quota()
	if len(q.Agents) != 1 {
		t.Fatalf("quota after the restart: %+v", q)
	}
	a := q.Agents[0]
	if a.Live || a.At != before.At || a.Account != "user@example.com" || len(a.Windows) != 1 || a.Windows[0].Percent != 10 {
		t.Fatalf("quota after the restart: %+v, before %+v", a, before)
	}

	// A process of the account again: the quota is live.
	if _, err := r.m.Send(context.Background(), running, "three", "网页"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the quota live", func() bool {
		q := r.m.Quota()
		return len(q.Agents) == 1 && q.Agents[0].Live
	})
}

// The records of the sessions found ended are read once the daemon serves (Options.Serving), each
// once: one with a call still open, or opened, is read before; one started before is not read as
// ended.
func TestEndedReadOnceServing(t *testing.T) {
	t.Parallel()
	r := newRig(t, nil)
	said := func(id string) string { return filepath.Join(r.cfg.StatePath(), "hold", id, fileSaid) }
	ended := func(text string) string {
		id, err := r.m.Create(context.Background(), api.NewSession{Cwd: r.cwd, Text: text}, "网页")
		if err != nil {
			t.Fatal(err)
		}
		r.waitState(id, "the reply", func(s *api.SessionState) bool {
			return s.Status == api.StatusIdle && s.Last != nil && s.Last.Text == "ok: "+text
		})
		if err := r.m.Stop(context.Background(), id); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "its record read as ended", func() bool { _, err := os.Stat(said(id)); return err == nil })
		return id
	}
	called, opened, started, left := ended("called"), ended("opened"), ended("started"), ended("left")
	if _, err := r.store.AddCall(store.Call{Session: called, Channel: "c", Seq: 1, Open: true}); err != nil {
		t.Fatal(err)
	}
	r.m.Close()
	// Gone: written again as a record is read as ended, and only then.
	for _, id := range []string{called, opened, started, left} {
		if err := os.Remove(said(id)); err != nil {
			t.Fatal(err)
		}
	}

	o := r.options()
	serving := make(chan struct{})
	o.Serving = serving
	r.start(o, func(n Notice) {
		if n.Kind == NoticeStarted { // told as it is started: its record opened there waits for nothing
			_, _ = r.m.Messages(n.Session, -1, -1)
		}
	})
	waitFor(t, "the called one read", func() bool { _, read := r.m.InTurn(called); return read })
	if s, err := r.m.State(called); err != nil || s.End == 0 {
		t.Fatalf("called: %+v, %v", s, err)
	}
	r.messages(opened)
	s, err := r.m.State(opened)
	if err != nil || s.End == 0 || s.Tail == nil || s.Tail.End != s.End || len(s.Tail.Blocks) != 2 || s.Tail.Blocks[1].Text != "ok: opened" {
		t.Fatalf("opened: %+v, tail %+v, %v", s, s.Tail, err)
	}
	for _, id := range []string{called, opened} {
		if err := os.Remove(said(id)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.m.Send(context.Background(), started, "again", "网页"); err != nil {
		t.Fatal(err)
	}
	r.waitState(started, "the reply", func(s *api.SessionState) bool { return s.Last != nil && s.Last.Text == "ok: again" })
	if s, err := r.m.State(left); err != nil || s.End != 0 {
		t.Fatalf("read before the daemon served: %+v, %v", s, err)
	}

	close(serving)
	waitFor(t, "the records read", func() bool {
		_, a := r.m.InTurn(opened)
		_, b := r.m.InTurn(left)
		return a && b
	})
	if s, err := r.m.State(left); err != nil || s.End == 0 {
		t.Errorf("not read once the daemon served: %+v, %v", s, err)
	}
	r.m.Close()
	for _, c := range []struct {
		name, id string
		want     bool
	}{{"called", called, false}, {"opened", opened, false}, {"started", started, false}, {"left", left, true}} {
		if _, err := os.Stat(said(c.id)); (err == nil) != c.want {
			t.Errorf("%s: read as ended once serving: %v, want %v", c.name, err == nil, c.want)
		}
	}
}

// A daemon that goes before it served (its start failed) is not held by what waits for that.
func TestCloseBeforeServing(t *testing.T) {
	t.Parallel()
	r := newRig(t, func(_ *config.Config, o *Options) { o.Serving = make(chan struct{}) })
	closed := make(chan struct{})
	go func() { r.m.Close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Fatal("Close waits for Serving")
	}
}
