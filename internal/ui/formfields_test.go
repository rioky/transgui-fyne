package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestMakeFormMobileLabelAboveField(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	entry := widget.NewEntry()
	obj := (&controller{isMobile: true}).makeForm([]formField{
		{label: "Host", widget: entry},
	})
	box, ok := obj.(*fyne.Container)
	if !ok {
		t.Fatalf("mobile makeForm returned %T, want *fyne.Container", obj)
	}
	if len(box.Objects) != 1 {
		t.Fatalf("mobile makeForm objects = %d, want 1 field group", len(box.Objects))
	}
	inner, ok := box.Objects[0].(*fyne.Container)
	if !ok {
		t.Fatalf("mobile field group is %T, want *fyne.Container", box.Objects[0])
	}
	if len(inner.Objects) != 2 {
		t.Fatalf("mobile field group objects = %d, want label + widget", len(inner.Objects))
	}
	label, ok := inner.Objects[0].(*widget.Label)
	if !ok {
		t.Fatalf("mobile field group first object is %T, want *widget.Label", inner.Objects[0])
	}
	if label.Text != "Host" {
		t.Fatalf("mobile label text = %q, want %q (rendered exactly as passed)", label.Text, "Host")
	}
	if inner.Objects[1] != entry {
		t.Fatalf("mobile field group second object is %T, want the entry", inner.Objects[1])
	}
}

func TestMakeFormMobileEmptyLabelWidgetAlone(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	check := widget.NewCheck("Enabled", nil)
	obj := (&controller{isMobile: true}).makeForm([]formField{
		{label: "", widget: check},
	})
	box, ok := obj.(*fyne.Container)
	if !ok {
		t.Fatalf("mobile makeForm returned %T, want *fyne.Container", obj)
	}
	if len(box.Objects) != 1 || box.Objects[0] != check {
		t.Fatalf("mobile empty-label field objects = %v, want just the widget", box.Objects)
	}
}

func TestMakeFormDesktopIsForm(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	entry := widget.NewEntry()
	obj := (&controller{isMobile: false}).makeForm([]formField{
		{label: "Host", widget: entry},
	})
	form, ok := obj.(*widget.Form)
	if !ok {
		t.Fatalf("desktop makeForm returned %T, want *widget.Form", obj)
	}
	if len(form.Items) != 1 {
		t.Fatalf("desktop form items = %d, want 1", len(form.Items))
	}
	if form.Items[0].Text != "Host" || form.Items[0].Widget != entry {
		t.Fatalf("desktop form item = %+v, want label Host with the entry", form.Items[0])
	}
}
