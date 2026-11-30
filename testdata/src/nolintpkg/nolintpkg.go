//nolint:constarr
package nolintpkg

import "lib"

func mutate() {
	lib.Slice[0] = 1
	lib.AutoArray[0] = 1
	_ = append(lib.Slice, 1)
}
