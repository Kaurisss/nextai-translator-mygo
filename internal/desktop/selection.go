package desktop

import "github.com/egoist/mygo"

type Selection struct {
	Position mygo.Point
	position mygo.Point
	point    Point
	window   uintptr
	hasPoint bool
}
