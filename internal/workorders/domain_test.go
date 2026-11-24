package workorders_test

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
	"github.com/Tony5897/opsgrid/internal/workorders"
)

func TestTransitionExhaustive(t *testing.T) {
	t.Parallel()
	for _, from := range workorders.AllStatuses() {
		for _, cmd := range workorders.AllCommands() {
			from, cmd := from, cmd
			t.Run(string(from)+"/"+string(cmd), func(t *testing.T) {
				t.Parallel()
				_, err := workorders.Transition(from, cmd)
				_, expectedOK := expected[from][cmd]
				if expectedOK && err != nil {
					t.Fatalf("want ok, got %v", err)
				}
				if !expectedOK && err == nil {
					t.Fatal("want InvalidTransition, got nil")
				}
				if !expectedOK && apperr.CodeOf(err) != apperr.CodeInvalidTransition {
					t.Fatalf("want InvalidTransition, got %v", err)
				}
			})
		}
	}
}

func TestTerminalStayTerminal(t *testing.T) {
	t.Parallel()
	for _, s := range []workorders.Status{workorders.StatusCompleted, workorders.StatusCancelled} {
		if !workorders.Terminal(s) {
			t.Fatalf("%s should be terminal", s)
		}
		for _, cmd := range workorders.AllCommands() {
			if _, err := workorders.Transition(s, cmd); err == nil {
				t.Fatalf("%s + %s should be illegal", s, cmd)
			}
		}
	}
}

func TestPropertyRandomSequences(t *testing.T) {
	t.Parallel()
	statuses := workorders.AllStatuses()
	commands := workorders.AllCommands()
	rapid.Check(t, func(t *rapid.T) {
		s := workorders.StatusDraft
		n := rapid.IntRange(1, 40).Draw(t, "steps")
		for i := 0; i < n; i++ {
			cmd := commands[rapid.IntRange(0, len(commands)-1).Draw(t, "cmd")]
			next, err := workorders.Transition(s, cmd)
			if err != nil {
				continue
			}
			// Next must be a known status.
			ok := false
			for _, st := range statuses {
				if st == next {
					ok = true
					break
				}
			}
			if !ok {
				t.Fatalf("unknown status %q", next)
			}
			if workorders.Terminal(s) {
				t.Fatalf("transitioned out of terminal %s via %s", s, cmd)
			}
			s = next
		}
		if workorders.Terminal(s) {
			for _, cmd := range commands {
				if _, err := workorders.Transition(s, cmd); err == nil {
					t.Fatalf("escaped terminal %s via %s", s, cmd)
				}
			}
		}
	})
}

// expected mirrors transitionTable for the exhaustive matrix.
var expected = map[workorders.Status]map[workorders.Command]workorders.Status{
	workorders.StatusDraft: {
		workorders.CmdSchedule: workorders.StatusScheduled,
		workorders.CmdCancel:   workorders.StatusCancelled,
	},
	workorders.StatusScheduled: {
		workorders.CmdSchedule:   workorders.StatusScheduled,
		workorders.CmdUnschedule: workorders.StatusDraft,
		workorders.CmdDispatch:   workorders.StatusDispatched,
		workorders.CmdCancel:     workorders.StatusCancelled,
	},
	workorders.StatusDispatched: {
		workorders.CmdSchedule:   workorders.StatusDispatched,
		workorders.CmdUnschedule: workorders.StatusDraft,
		workorders.CmdStart:      workorders.StatusInProgress,
		workorders.CmdCancel:     workorders.StatusCancelled,
	},
	workorders.StatusInProgress: {
		workorders.CmdBlock:    workorders.StatusBlocked,
		workorders.CmdComplete: workorders.StatusCompleted,
		workorders.CmdCancel:   workorders.StatusCancelled,
	},
	workorders.StatusBlocked: {
		workorders.CmdResume: workorders.StatusInProgress,
		workorders.CmdCancel: workorders.StatusCancelled,
	},
	workorders.StatusCompleted: {},
	workorders.StatusCancelled: {},
}
