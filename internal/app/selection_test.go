package app

import (
	"context"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestSelectionToolbarFitsFourActions(t *testing.T) {
	a := testApp(t)
	a.Data.Settings.UIFontSize = 24
	tt := ui.NewTester(a.selectionToolbar, 144, 40)
	var previousRight float32
	for _, label := range []string{"翻译", "润色", "总结", "分析"} {
		bounds, ok := tt.Find(label)
		if !ok || bounds.W < 30 || bounds.H < 30 || bounds.X < previousRight || bounds.X+bounds.W > 144 || bounds.Y < 0 || bounds.Y+bounds.H > 40 {
			t.Fatalf("%s does not fit in the toolbar: %+v", label, bounds)
		}
		previousRight = bounds.X + bounds.W
	}
}

func TestSelectionToolbarPosition(t *testing.T) {
	area := mygo.Rectangle{X: -1200, Y: 40, Width: 1200, Height: 800}
	for _, test := range []struct {
		name   string
		bounds mygo.Rectangle
		want   mygo.Point
	}{
		{"below multiline selection", mygo.Rectangle{X: -950, Y: 80, Width: 500, Height: 72}, mygo.Point{X: -950, Y: 160}},
		{"above selection at work area edge", mygo.Rectangle{X: -90, Y: 780, Width: 60, Height: 25}, mygo.Point{X: -144, Y: 732}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := selectionToolbarPosition(test.bounds, area, 144, 40); got != test.want {
				t.Fatalf("position = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestSelectionDismissCancelsOnlySelectionWork(t *testing.T) {
	for _, fromSelection := range []bool{true, false} {
		a := testApp(t)
		a.post = func(fn func()) { fn() }
		a.stopSelectionWatch = func() {}
		a.selectionWatchGeneration = 1
		read, cancelRead := context.WithCancel(context.Background())
		request, cancelRequest := context.WithCancel(context.Background())
		a.selectionCancel, a.cancel = cancelRead, cancelRequest
		a.busy, a.generation, a.inlineGeneration = true, 1, 1
		a.inlineFromSelection = fromSelection
		a.selectedText, a.selectedWindow = "old selection", 1

		a.selectionDismiss(1, mygo.Point{}, true)
		if read.Err() == nil || a.selectedText != "" || a.selectedWindow != 0 {
			t.Fatal("dismissal left the old selection active")
		}
		if (request.Err() != nil) != fromSelection || (a.inlineGeneration == 0) != fromSelection || a.busy == fromSelection {
			t.Fatalf("dismissal affected the wrong request: fromSelection=%v err=%v busy=%v inline=%d", fromSelection, request.Err(), a.busy, a.inlineGeneration)
		}
		cancelRequest()
	}
}
