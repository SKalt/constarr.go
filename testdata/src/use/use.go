package use

import "lib"

func use() {
	lib.Array[0] = 1         // want `assignment to Array`
	lib.Slice = nil          // want `assignment to Slice`
	_ = append(lib.Slice, 1) // want `appending to Slice`
	lib.AutoArray[0] = 1     // want `assignment to AutoArray`

	lib.Slice = nil //nolint:constarr

	lib.Mutable[0] = 1         // no diagnostic
	lib.Mutable = nil          // no diagnostic
	_ = append(lib.Mutable, 1) // no diagnostic
}

//nolint:constarr
func useWithoutNolint() {
	lib.Slice[0] = 1
	lib.AutoArray[0] = 1
	_ = append(lib.Slice, 1)
}
