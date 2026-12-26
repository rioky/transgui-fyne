package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// formField is one labelled control for makeForm. The label is rendered
// exactly as passed (FormItem labels had no trailing colon; some callers
// already include one).
type formField struct {
	label  string
	widget fyne.CanvasObject
}

// makeForm builds a labelled-field group that fits narrow screens.
// On desktop it uses widget.NewForm, which puts the label beside the
// widget in a fixed label column. On mobile (~360px) that column
// squeezes entries and overflows, so each label goes above its widget
// in a full-width VBox instead. A field with an empty label is rendered
// as the widget alone on both layouts.
func (c *controller) makeForm(fields []formField) fyne.CanvasObject {
	if c != nil && c.isMobile {
		objects := make([]fyne.CanvasObject, 0, len(fields))
		for _, field := range fields {
			if field.label == "" {
				objects = append(objects, field.widget)
				continue
			}
			label := widget.NewLabel(field.label)
			label.Wrapping = fyne.TextWrapWord
			objects = append(objects, container.NewVBox(label, field.widget))
		}
		return container.NewVBox(objects...)
	}
	items := make([]*widget.FormItem, 0, len(fields))
	for _, field := range fields {
		items = append(items, widget.NewFormItem(field.label, field.widget))
	}
	return widget.NewForm(items...)
}
