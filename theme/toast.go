package theme

import (
	"fmt"
	"strings"

	"github.com/govex-go/govex/pkg/flow"
)

// MaxVisibleToasts caps the number of concurrently visible toast cards per session.
const MaxVisibleToasts = 5

// DefaultToastDurationMs is the default auto-dismiss timeout for transient toasts.
const DefaultToastDurationMs = 4500

// ToastItem represents one active notification in the session toast queue.
type ToastItem struct {
	ID          int
	Kind        string // "info", "success", "warning", "error"
	Title       string
	Description string
	ActionLabel string
	ActionTag   string
	DurationMs  int // 0 disables auto-dismiss
	Closable    bool
}

// ToastInput configures a new toast notification pushed via theme.Toasts.Actions.Push.
type ToastInput struct {
	Kind        string
	Title       string
	Description string
	ActionLabel string
	ActionTag   string
	DurationMs  int
	Persistent  bool
	HideClose   bool
}

// ToastState holds the session-isolated toast queue and viewport configuration.
type ToastState struct {
	Items            []ToastItem
	NextID           int
	Position         string
	LastAnnouncement string
}

// ToastActions exposes typed helpers to push, dismiss, and reposition toast notifications.
type ToastActions struct {
	Push        func(in ToastInput) int
	Info        func(title, description string) int
	Success     func(title, description string) int
	Warning     func(title, description string) int
	Error       func(title, description string) int
	Dismiss     func(id int)
	Clear       func()
	SetPosition func(position string)
}

func normalizeToastKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "success", "warning", "error", "info":
		return strings.ToLower(strings.TrimSpace(kind))
	default:
		return "info"
	}
}

func normalizeToastPosition(pos string) string {
	switch strings.ToLower(strings.TrimSpace(pos)) {
	case "top-right", "top-left", "top-center", "bottom-right", "bottom-left", "bottom-center":
		return strings.ToLower(strings.TrimSpace(pos))
	default:
		return "bottom-right"
	}
}

func formatToastAnnouncement(item ToastItem) string {
	prefix := "Notice"
	switch item.Kind {
	case "success":
		prefix = "Success"
	case "warning":
		prefix = "Warning"
	case "error":
		prefix = "Error"
	}
	if item.Title != "" && item.Description != "" {
		return fmt.Sprintf("%s: %s. %s", prefix, item.Title, item.Description)
	}
	if item.Title != "" {
		return fmt.Sprintf("%s: %s", prefix, item.Title)
	}
	return fmt.Sprintf("%s: %s", prefix, item.Description)
}

// Toasts is the per-session reactive toast notification store.
// Bind it inside any component with `flow toasts = theme.Toasts`.
var Toasts = flow.DefineWithActions(
	"vexui.toasts",
	ToastState{NextID: 1, Position: "bottom-right"},
	func(ctrl flow.Controller[ToastState]) ToastActions {
		push := func(in ToastInput) int {
			kind := normalizeToastKind(in.Kind)
			duration := in.DurationMs
			if in.Persistent {
				duration = 0
			} else if duration <= 0 {
				duration = DefaultToastDurationMs
			}
			var createdID int
			ctrl.Mutate(func(s *ToastState) {
				if s.NextID <= 0 {
					s.NextID = 1
				}
				id := s.NextID
				s.NextID++
				createdID = id

				item := ToastItem{
					ID:          id,
					Kind:        kind,
					Title:       in.Title,
					Description: in.Description,
					ActionLabel: in.ActionLabel,
					ActionTag:   in.ActionTag,
					DurationMs:  duration,
					Closable:    !in.HideClose,
				}
				s.Items = append(s.Items, item)
				s.LastAnnouncement = formatToastAnnouncement(item)

				// Keep at most MaxVisibleToasts visible by evicting oldest transient items first.
				for len(s.Items) > MaxVisibleToasts {
					evictIdx := -1
					for i := range s.Items {
						if s.Items[i].DurationMs > 0 {
							evictIdx = i
							break
						}
					}
					if evictIdx == -1 {
						evictIdx = 0
					}
					s.Items = append(s.Items[:evictIdx], s.Items[evictIdx+1:]...)
				}
			})
			return createdID
		}

		return ToastActions{
			Push: push,
			Info: func(title, description string) int {
				return push(ToastInput{Kind: "info", Title: title, Description: description})
			},
			Success: func(title, description string) int {
				return push(ToastInput{Kind: "success", Title: title, Description: description})
			},
			Warning: func(title, description string) int {
				return push(ToastInput{Kind: "warning", Title: title, Description: description, DurationMs: 5500})
			},
			Error: func(title, description string) int {
				return push(ToastInput{Kind: "error", Title: title, Description: description, DurationMs: 6500})
			},
			Dismiss: func(id int) {
				ctrl.Mutate(func(s *ToastState) {
					out := make([]ToastItem, 0, len(s.Items))
					for _, it := range s.Items {
						if it.ID != id {
							out = append(out, it)
						}
					}
					s.Items = out
				})
			},
			Clear: func() {
				ctrl.Mutate(func(s *ToastState) {
					s.Items = nil
					s.LastAnnouncement = ""
				})
			},
			SetPosition: func(position string) {
				norm := normalizeToastPosition(position)
				ctrl.Mutate(func(s *ToastState) {
					s.Position = norm
				})
			},
		}
	},
)
