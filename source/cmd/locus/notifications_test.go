package main

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/oneo-dev/locus/internal/preferences"
)

func TestNoticesRenderAsToasts(t *testing.T) {
	a := &application{cfg: preferences.Default()}
	a.cfg.Language = "english"
	a.errorNotice("first line\nsecond line")
	a.successNotice("Saved")
	if len(a.notices) != 2 {
		t.Fatalf("queued %d notices, want 2", len(a.notices))
	}
	if a.notices[0].kind != ui.ToastError || a.notices[0].title != "first line" || a.notices[0].description != "second line" {
		t.Fatalf("error notice %+v", a.notices[0])
	}
	if a.notices[1].kind != ui.ToastSuccess || a.notices[1].title != "Saved" {
		t.Fatalf("success notice %+v", a.notices[1])
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return a.root(cx)
	}, nsgotest.Size(650, 400))

	if len(a.notices) != 0 {
		t.Fatalf("flush left %d notices queued", len(a.notices))
	}
	if !hasText(app, "first line") || !hasText(app, "second line") || !hasText(app, "Saved") {
		t.Fatalf("toasts missing after flush: %q", app.Texts())
	}
	app.Post(func() { a.errorNotice("") })
	app.Settle()
	if len(a.notices) != 0 {
		t.Fatal("an empty message queued a notice")
	}
}

// Enter pressed again after it closed a notice leaves the ones beside it.
func TestASecondEnterLeavesTheNextNotice(t *testing.T) {
	for i, closed := range []string{"One", "Two", "Three"} {
		for _, button := range []string{"close", "action"} {
			t.Run(closed+" "+button, func(t *testing.T) {
				a := &application{cfg: preferences.Default()}
				a.cfg.Language = "en"
				ran := 0
				// Notices with an action stay until they are closed.
				for _, title := range []string{"One", "Two", "Three"} {
					a.actionNotice(title, "", "Run", func() { ran++ })
				}
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					return a.root(cx)
				}, nsgotest.Size(650, 400), nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}))
				app.Advance(time.Second)

				target := fmt.Sprintf("id:%s-%s", closed, button)
				app.Focus(target)
				for _, press := range []string{"first", "second"} {
					app.Key("Enter")
					app.Advance(time.Second)
					for j, title := range []string{"One", "Two", "Three"} {
						if got := app.Exists("id:" + title); got != (i != j) {
							t.Fatalf("after the %s Enter on %s, notice %s shown = %v", press, target, title, got)
						}
					}
				}
				if want := map[string]int{"close": 0, "action": 1}[button]; ran != want {
					t.Fatalf("actions ran %d times, want %d", ran, want)
				}
			})
		}
	}
}

func TestModelErrorReportsOnce(t *testing.T) {
	a := &application{cfg: preferences.Default()}
	a.model.Error = errors.New("scan failed")
	a.changed()
	a.changed()
	if len(a.notices) != 1 || a.notices[0].title != "scan failed" {
		t.Fatalf("repeated error queued %+v", a.notices)
	}
	a.model.Error = nil
	a.changed()
	a.model.Error = errors.New("scan failed")
	a.changed()
	if len(a.notices) != 2 {
		t.Fatalf("a cleared error did not report again: %+v", a.notices)
	}
}
