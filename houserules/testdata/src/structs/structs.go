package structs

import "image"

type projection struct{ desktop, canvas image.Rectangle } // want `struct declaration has fields`

type (
	alias = struct{ Value int } // want `struct declaration has fields`

	// want +1 `struct declaration has fields`
	record[Value any] struct{
		alias; Data Value `json:"data"` }
)

// want +1 `struct declaration has fields`
type inlineFields struct {
	first int; second int
}

// want +1 `struct declaration has fields`
type inlineOpening struct { value int
}

// want +1 `struct declaration has fields`
type inlineClosing struct {
	value int }

type commented struct{ /* keep this comment */ value int } // want `struct declaration has fields`

type empty struct{}

type alreadyExpanded struct {
	desktop, canvas image.Rectangle
}
