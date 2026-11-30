package a

//constarr:immutable
var notAnArray int // want `//constarr:immutable may only annotate`

//constarr:immutable
var pointerToArray = &[2]int{} // want `//constarr:immutable may only annotate`

type myInt int

//constarr:immutable
var namedInt myInt // want `//constarr:immutable may only annotate`

//constarr:immutable
var (
	groupInvalid int   // want `//constarr:immutable may only annotate`
	groupValid   []int // want groupValid:"constarr:immutable"
)

//nolint:constarr
var suppressedInvalid int //constarr:immutable
