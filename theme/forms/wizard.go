package forms

import (
	"encoding/json"
	"hash/fnv"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// WizardStorageKey is the sessionStorage key holding the serialized wizard state.
	WizardStorageKey = "wizard-state"
	// WizardStepCount is the total number of steps in the wizard.
	WizardStepCount = 4
	// WizardMinNameLength is the minimum trimmed length of the project name.
	WizardMinNameLength = 3
	// WizardMaxNameLength is the maximum length of the project name.
	WizardMaxNameLength = 60
	// WizardMaxDescriptionLength is the maximum length of the optional description.
	WizardMaxDescriptionLength = 240
)

const (
	// WizardHydrateEffectKey is the stable client effect key used to restore saved progress.
	WizardHydrateEffectKey = "vx-wizard-hydrate"
	// WizardClearEffectKey is the client effect key that wipes sessionStorage after submit.
	WizardClearEffectKey = "vx-wizard-clear"
	wizardSaveEffectKey  = "vx-wizard-save:"
)

// WizardOption describes one selectable card or chip option in the wizard.
type WizardOption struct {
	Value       string
	Label       string
	Description string
}

// WizardStep describes one step in the wizard stepper.
type WizardStep struct {
	Key   string
	Label string
}

// WizardState is the serializable snapshot persisted to sessionStorage.
type WizardState struct {
	Step        int      `json:"step"`
	MaxStep     int      `json:"maxStep"`
	ProjectName string   `json:"projectName"`
	Description string   `json:"description"`
	Team        string   `json:"team"`
	Stack       []string `json:"stack"`
}

// WizardSteps lists the four wizard steps in display order.
var WizardSteps = []WizardStep{
	{Key: "basics", Label: "Basics"},
	{Key: "team", Label: "Team"},
	{Key: "stack", Label: "Stack"},
	{Key: "review", Label: "Review"},
}

// WizardTeamOptions lists the single-select team size cards.
var WizardTeamOptions = []WizardOption{
	{Value: "solo", Label: "Solo", Description: "Just me"},
	{Value: "small", Label: "Small", Description: "2–5 people"},
	{Value: "medium", Label: "Medium", Description: "6–20 people"},
	{Value: "enterprise", Label: "Enterprise", Description: "20+ people"},
}

// WizardStackOptions lists the multi-select technology chips.
var WizardStackOptions = []WizardOption{
	{Value: "react", Label: "React"},
	{Value: "vue", Label: "Vue"},
	{Value: "svelte", Label: "Svelte"},
	{Value: "nextjs", Label: "Next.js"},
	{Value: "astro", Label: "Astro"},
	{Value: "node", Label: "Node"},
	{Value: "python", Label: "Python"},
	{Value: "go", Label: "Go"},
	{Value: "rust", Label: "Rust"},
	{Value: "postgres", Label: "Postgres"},
}

// WizardTrim trims leading and trailing whitespace before validation.
func WizardTrim(raw string) string {
	return strings.TrimSpace(raw)
}

// WizardRuneCount returns the number of Unicode code points in s.
func WizardRuneCount(s string) int {
	return utf8.RuneCountInString(s)
}

// WizardTruncateRunes limits s to at most max Unicode code points.
func WizardTruncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	out := make([]rune, 0, max)
	for _, r := range s {
		if len(out) == max {
			break
		}
		out = append(out, r)
	}
	return string(out)
}

// ValidateWizardProjectName validates the trimmed project name and returns an error message ("" when valid).
func ValidateWizardProjectName(raw string) string {
	name := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(name)
	if n == 0 {
		return "Project name is required."
	}
	if n < WizardMinNameLength {
		return "Project name must be at least 3 characters."
	}
	if n > WizardMaxNameLength {
		return "Project name must be 60 characters or fewer."
	}
	return ""
}

// ValidateWizardDescription validates the trimmed optional description and returns an error message ("" when valid).
func ValidateWizardDescription(raw string) string {
	if utf8.RuneCountInString(strings.TrimSpace(raw)) > WizardMaxDescriptionLength {
		return "Description must be 240 characters or fewer."
	}
	return ""
}

// WizardNameValid reports whether the project name passes validation.
func WizardNameValid(raw string) bool {
	return ValidateWizardProjectName(raw) == ""
}

// WizardDescriptionCounter formats the live description character counter.
func WizardDescriptionCounter(raw string) string {
	return strconv.Itoa(utf8.RuneCountInString(raw)) + " / " + strconv.Itoa(WizardMaxDescriptionLength)
}

// WizardTeamValid reports whether value matches one of the team options.
func WizardTeamValid(value string) bool {
	for _, opt := range WizardTeamOptions {
		if opt.Value == value {
			return true
		}
	}
	return false
}

// WizardNormalizeTeam returns a valid team value or "".
func WizardNormalizeTeam(value string) string {
	value = strings.TrimSpace(value)
	if WizardTeamValid(value) {
		return value
	}
	return ""
}

// WizardFindTeam returns the matching team option.
func WizardFindTeam(value string) (WizardOption, bool) {
	for _, opt := range WizardTeamOptions {
		if opt.Value == value {
			return opt, true
		}
	}
	return WizardOption{}, false
}

// WizardTeamSummary formats the team answer for the review step.
func WizardTeamSummary(value string) string {
	opt, ok := WizardFindTeam(value)
	if !ok {
		return "Not selected"
	}
	if opt.Description == "" {
		return opt.Label
	}
	return opt.Label + " — " + opt.Description
}

// WizardStackValid reports whether value matches one of the stack options.
func WizardStackValid(value string) bool {
	for _, opt := range WizardStackOptions {
		if opt.Value == value {
			return true
		}
	}
	return false
}

// WizardNormalizeStack filters unknown values, removes duplicates, and preserves canonical option order.
func WizardNormalizeStack(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	selected := make(map[string]bool, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if WizardStackValid(v) {
			selected[v] = true
		}
	}
	if len(selected) == 0 {
		return nil
	}
	out := make([]string, 0, len(selected))
	for _, opt := range WizardStackOptions {
		if selected[opt.Value] {
			out = append(out, opt.Value)
		}
	}
	return out
}

// WizardHasStack reports whether stack contains value.
func WizardHasStack(stack []string, value string) bool {
	for _, v := range stack {
		if v == value {
			return true
		}
	}
	return false
}

// WizardSelectedStack collects the selected stack values from checkbox flags in option order.
func WizardSelectedStack(react, vue, svelte, nextjs, astro, node, python, goLang, rust, postgres bool) []string {
	flags := []bool{react, vue, svelte, nextjs, astro, node, python, goLang, rust, postgres}
	out := make([]string, 0, len(flags))
	for i, on := range flags {
		if on && i < len(WizardStackOptions) {
			out = append(out, WizardStackOptions[i].Value)
		}
	}
	return out
}

// WizardStackLabels returns the display labels for the selected stack in canonical order.
func WizardStackLabels(stack []string) []string {
	if len(stack) == 0 {
		return nil
	}
	selected := make(map[string]bool, len(stack))
	for _, v := range stack {
		selected[v] = true
	}
	out := make([]string, 0, len(stack))
	for _, opt := range WizardStackOptions {
		if selected[opt.Value] {
			out = append(out, opt.Label)
		}
	}
	return out
}

// WizardStackSummary formats the selected stack for the review step.
func WizardStackSummary(stack []string) string {
	labels := WizardStackLabels(stack)
	if len(labels) == 0 {
		return "No technologies selected"
	}
	return strings.Join(labels, ", ")
}

// WizardPrefixValid reports whether every step up to and including index is valid.
func WizardPrefixValid(index int, basicsValid, teamValid, stackValid bool) bool {
	switch index {
	case 0:
		return basicsValid
	case 1:
		return basicsValid && teamValid
	case 2, 3:
		return basicsValid && teamValid && stackValid
	default:
		return false
	}
}

// WizardDotState returns the visual state of a stepper dot: "pending", "active", or "complete".
func WizardDotState(index, step, maxStep int, basicsValid, teamValid, stackValid, submitted bool) string {
	if submitted {
		return "complete"
	}
	if index == step {
		return "active"
	}
	if index >= 0 && index <= maxStep && WizardPrefixValid(index, basicsValid, teamValid, stackValid) {
		return "complete"
	}
	return "pending"
}

// WizardConnectorFilled reports whether the connector before step item index is filled.
func WizardConnectorFilled(index, maxStep int, basicsValid, teamValid, stackValid, submitted bool) bool {
	if index <= 0 {
		return false
	}
	if submitted {
		return true
	}
	return maxStep >= index && WizardPrefixValid(index-1, basicsValid, teamValid, stackValid)
}

// WizardProgressPercent returns the top progress bar width for the current step.
func WizardProgressPercent(step int) string {
	if step < 0 {
		step = 0
	}
	if step > WizardStepCount-1 {
		step = WizardStepCount - 1
	}
	return strconv.Itoa((step+1)*100/WizardStepCount) + "%"
}

// WizardStepLabel formats the "Step N of 4" eyebrow label.
func WizardStepLabel(step int) string {
	if step < 0 {
		step = 0
	}
	if step > WizardStepCount-1 {
		step = WizardStepCount - 1
	}
	return "Step " + strconv.Itoa(step+1) + " of " + strconv.Itoa(WizardStepCount)
}

// WizardStepNumber formats the numbered dot label.
func WizardStepNumber(index int) string {
	return strconv.Itoa(index + 1)
}

func clampWizardInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func sanitizeWizardState(st WizardState) WizardState {
	st.ProjectName = WizardTruncateRunes(st.ProjectName, WizardMaxNameLength)
	st.Description = WizardTruncateRunes(st.Description, WizardMaxDescriptionLength)
	st.Team = WizardNormalizeTeam(st.Team)
	st.Stack = WizardNormalizeStack(st.Stack)
	st.Step = clampWizardInt(st.Step, 0, WizardStepCount-1)
	st.MaxStep = clampWizardInt(st.MaxStep, 0, WizardStepCount-1)

	basics := WizardNameValid(st.ProjectName) && ValidateWizardDescription(st.Description) == ""
	team := WizardTeamValid(st.Team)
	stack := len(st.Stack) > 0

	maxAllowed := 0
	if basics {
		maxAllowed = 1
	}
	if basics && team {
		maxAllowed = 2
	}
	if basics && team && stack {
		maxAllowed = 3
	}
	if st.Step > maxAllowed {
		st.Step = maxAllowed
	}
	if st.MaxStep > maxAllowed {
		st.MaxStep = maxAllowed
	}
	if st.MaxStep < st.Step {
		st.MaxStep = st.Step
	}
	return st
}

// WizardSnapshotJSON builds the sanitized JSON snapshot for the given wizard fields.
func WizardSnapshotJSON(step, maxStep int, projectName, description, team string, stack []string) string {
	return EncodeWizardState(WizardState{
		Step:        step,
		MaxStep:     maxStep,
		ProjectName: projectName,
		Description: description,
		Team:        team,
		Stack:       stack,
	})
}

// EncodeWizardState serializes a sanitized wizard snapshot as JSON.
func EncodeWizardState(st WizardState) string {
	st = sanitizeWizardState(st)
	b, err := json.Marshal(st)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// DecodeWizardState parses and sanitizes a persisted wizard snapshot.
func DecodeWizardState(raw string) (WizardState, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 8192 {
		return WizardState{}, false
	}
	var st WizardState
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return WizardState{}, false
	}
	return sanitizeWizardState(st), true
}

// WizardHydrateScript returns the browser effect body that restores sessionStorage state
// through the hidden bound input and hidden server-handler button.
func WizardHydrateScript() string {
	return `
const saved = (() => {
  try { return window.sessionStorage.getItem(` + strconv.Quote(WizardStorageKey) + `) || ""; }
  catch (e) { return ""; }
})();
const input = document.querySelector("[data-vx-wizard-hydrate-input]");
const button = document.querySelector("[data-vx-wizard-hydrate-btn]");
if (input && button) {
  input.value = saved;
  button.click();
}
`
}

// WizardPersistScript returns the browser effect body that saves snapshot to sessionStorage.
func WizardPersistScript(snapshot string) string {
	return `try { window.sessionStorage.setItem(` + strconv.Quote(WizardStorageKey) + `, ` + strconv.Quote(snapshot) + `); } catch (e) {}`
}

// WizardClearScript returns the browser effect body that removes the saved wizard state.
func WizardClearScript() string {
	return `try { window.sessionStorage.removeItem(` + strconv.Quote(WizardStorageKey) + `); } catch (e) {}`
}

// WizardPersistEffectKey hashes the snapshot so each distinct state triggers a new save effect.
func WizardPersistEffectKey(snapshot string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(snapshot))
	return wizardSaveEffectKey + strconv.FormatUint(h.Sum64(), 36)
}
