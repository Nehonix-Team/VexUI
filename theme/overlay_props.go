package theme

// ModalOptions groups visual and behavioral options for <Modal />.
type ModalOptions struct {
	Title           string
	Description     string
	Size            string // "sm", "md", "lg", "xl", "full"
	Blur            bool
	CloseOnBackdrop bool
	Closable        bool
}

// DefaultModalOptions returns sensible defaults for <Modal />.
func DefaultModalOptions() ModalOptions {
	return ModalOptions{
		Size:            "md",
		Blur:            true,
		CloseOnBackdrop: true,
		Closable:        true,
	}
}

// DrawerOptions groups visual and behavioral options for <DrawerModal />.
type DrawerOptions struct {
	Side            string // "right", "left", "bottom"
	Size            string // "sm", "md", "lg"
	Title           string
	Description     string
	Blur            bool
	CloseOnBackdrop bool
	Closable        bool
}

// DefaultDrawerOptions returns sensible defaults for <DrawerModal />.
func DefaultDrawerOptions() DrawerOptions {
	return DrawerOptions{
		Side:            "right",
		Size:            "md",
		Blur:            true,
		CloseOnBackdrop: true,
		Closable:        true,
	}
}

// ConfirmOptions groups copy and visual options for <ConfirmDialog />.
type ConfirmOptions struct {
	Kind            string // "danger", "warning", "success", "info"
	Title           string
	Description     string
	ConfirmLabel    string
	CancelLabel     string
	ConfirmVariant  string
	Loading         bool
	CloseOnBackdrop bool
}

// DefaultConfirmOptions returns sensible defaults for <ConfirmDialog />.
func DefaultConfirmOptions() ConfirmOptions {
	return ConfirmOptions{
		Kind:         "danger",
		Title:        "Confirm action",
		ConfirmLabel: "Confirm",
		CancelLabel:  "Cancel",
	}
}

// PromptOptions groups field, copy, and validation options for <PromptDialog />.
type PromptOptions struct {
	Title           string
	Description     string
	Label           string
	Placeholder     string
	InitialValue    string
	InputType       string
	ConfirmLabel    string
	CancelLabel     string
	ConfirmVariant  string
	Hint            string
	ErrorText       string
	Required        bool
	Loading         bool
	CloseOnBackdrop bool
}

// DefaultPromptOptions returns sensible defaults for <PromptDialog />.
func DefaultPromptOptions() PromptOptions {
	return PromptOptions{
		InputType:       "text",
		ConfirmLabel:    "Continue",
		CancelLabel:     "Cancel",
		ConfirmVariant:  "primary",
		Required:        true,
		CloseOnBackdrop: true,
	}
}
