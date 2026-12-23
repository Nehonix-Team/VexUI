// Package toast exposes the public per-session reactive toast store and types
// for VexUI's <Toaster /> component without exposing internal theme style builders.
//
// Usage inside any .gox component or page:
//
//	from "vexui" use { Toaster, Button }
//	import "vexui/toast"
//
//	export component Example() {
//	    flow toasts = toast.Store
//	    return (
//	        <Button onClick={() => toasts.Actions.Success("Saved", "Profile updated.")}>
//	            Notify
//	        </Button>
//	    )
//	}
package toast

import "github.com/Nehonix-Team/VexUI/theme"

// MaxVisible is the maximum number of concurrently visible toast cards per session.
const MaxVisible = theme.MaxVisibleToasts

// DefaultDurationMs is the default auto-dismiss timeout (in milliseconds) for transient toasts.
const DefaultDurationMs = theme.DefaultToastDurationMs

// Item represents one active notification in the session toast queue.
type Item = theme.ToastItem

// Input configures a custom toast notification pushed via Store.Actions.Push.
type Input = theme.ToastInput

// State holds the session-isolated toast queue and viewport configuration.
type State = theme.ToastState

// Actions exposes typed helpers (Info, Success, Warning, Error, Push, Dismiss, Clear, SetPosition).
type Actions = theme.ToastActions

// Store is the per-session reactive toast notification flow read by <Toaster />.
// Bind it in any component with: `flow toasts = toast.Store`.
var Store = theme.Toasts
