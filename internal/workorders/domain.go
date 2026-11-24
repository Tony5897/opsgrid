// Package workorders owns the work-order aggregate (Gate 2).
package workorders

import (
	"fmt"

	"github.com/Tony5897/opsgrid/internal/platform/apperr"
)

// Status is a work-order lifecycle state.
type Status string

const (
	StatusDraft       Status = "draft"
	StatusScheduled   Status = "scheduled"
	StatusDispatched  Status = "dispatched"
	StatusInProgress  Status = "in_progress"
	StatusBlocked     Status = "blocked"
	StatusCompleted   Status = "completed"
	StatusCancelled   Status = "cancelled"
)

// Command is a domain transition intent.
type Command string

const (
	CmdSchedule   Command = "schedule"
	CmdUnschedule Command = "unschedule"
	CmdDispatch   Command = "dispatch"
	CmdStart      Command = "start"
	CmdBlock      Command = "block"
	CmdResume     Command = "resume"
	CmdComplete   Command = "complete"
	CmdCancel     Command = "cancel"
)

// AllStatuses is every lifecycle value (for exhaustive tests / CHECK alignment).
func AllStatuses() []Status {
	return []Status{
		StatusDraft, StatusScheduled, StatusDispatched, StatusInProgress,
		StatusBlocked, StatusCompleted, StatusCancelled,
	}
}

// AllCommands is every transition command.
func AllCommands() []Command {
	return []Command{
		CmdSchedule, CmdUnschedule, CmdDispatch, CmdStart,
		CmdBlock, CmdResume, CmdComplete, CmdCancel,
	}
}

// Transition applies cmd to from. Returns the next status or InvalidTransition.
func Transition(from Status, cmd Command) (Status, error) {
	next, ok := transitionTable[from][cmd]
	if !ok {
		return "", apperr.New(apperr.CodeInvalidTransition,
			fmt.Sprintf("Cannot %s a work order in status %s.", cmd, from))
	}
	return next, nil
}

// AllowedCommands lists commands valid from status (for UI buttons).
func AllowedCommands(from Status) []Command {
	m := transitionTable[from]
	out := make([]Command, 0, len(m))
	for _, c := range AllCommands() {
		if _, ok := m[c]; ok {
			out = append(out, c)
		}
	}
	return out
}

// Terminal reports completed/cancelled.
func Terminal(s Status) bool {
	return s == StatusCompleted || s == StatusCancelled
}

// transitionTable encodes IMPLEMENTATION_PLAN §4.5.
// schedule on scheduled/dispatched is a reassign (status unchanged).
var transitionTable = map[Status]map[Command]Status{
	StatusDraft: {
		CmdSchedule: StatusScheduled,
		CmdCancel:   StatusCancelled,
	},
	StatusScheduled: {
		CmdSchedule:   StatusScheduled,
		CmdUnschedule: StatusDraft,
		CmdDispatch:   StatusDispatched,
		CmdCancel:     StatusCancelled,
	},
	StatusDispatched: {
		CmdSchedule:   StatusDispatched,
		CmdUnschedule: StatusDraft,
		CmdStart:      StatusInProgress,
		CmdCancel:     StatusCancelled,
	},
	StatusInProgress: {
		CmdBlock:    StatusBlocked,
		CmdComplete: StatusCompleted,
		CmdCancel:   StatusCancelled,
	},
	StatusBlocked: {
		CmdResume: StatusInProgress,
		CmdCancel: StatusCancelled,
	},
	StatusCompleted: {},
	StatusCancelled: {},
}
