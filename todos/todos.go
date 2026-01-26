package todos

import "fmt"

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func (t Todo) renderHTML() string {
	completedStatus := ""
	bgColor := "white"
	buttonText := "Complete"
	if t.Completed {
		completedStatus = " (Completed)"
		bgColor = "#f0f0f0" // Light grey
		buttonText = "Uncomplete"
	}
	return fmt.Sprintf(`
<div class="todo-item" id="todo-%d" style="background-color: %s;">
<p><strong>%s</strong>%s</p>
<button hx-delete="/todos/%d"
hx-target="#todo-%d"
hx-swap="outerHTML"
type="button">
Delete
</button>
<button hx-patch="/todos/%d"
hx-target="#todo-%d"
hx-swap="outerHTML"
hx-include="#todo-%d [name=completed]"
type="button">%s</button>
<input type="hidden" name="completed" value="%t" />
</div>`, t.ID, bgColor, t.Title, completedStatus, t.ID, t.ID, t.ID, t.ID, t.ID, buttonText, !t.Completed)
}
