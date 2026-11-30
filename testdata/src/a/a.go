package a

//constarr:immutable
var digits = [...]int{0, 1, 2, 3} // want digits:"constarr:immutable"

//constarr:immutable
var names = []string{"alice", "bob"} // want names:"constarr:immutable"

//constarr:immutable
var specA, specB []int // want specA:"constarr:immutable" specB:"constarr:immutable"

//constarr:immutable
var (
	groupedA = [2]int{} // want groupedA:"constarr:immutable"
	groupedB = []int{}  // want groupedB:"constarr:immutable"
)

var (
	//constarr:immutable
	specMarked    = []int{} // want specMarked:"constarr:immutable"
	specNotMarked = []int{}
)

var trailing = []int{} //constarr:immutable // want trailing:"constarr:immutable"

var notMarked = []int{}
var notMarkedArray = [2]int{}      // want notMarkedArray:"constarr:immutable"
var inferredArray = [...]int{1, 2} // want inferredArray:"constarr:immutable"

type sliceAlias []int
type arrayAlias [2]int

var unmarkedAliased arrayAlias // want unmarkedAliased:"constarr:immutable"

//constarr:immutable
var aliased sliceAlias // want aliased:"constarr:immutable"

func assignments() {
	digits = [4]int{} // want `assignment to digits`
	digits[0] = 1     // want `assignment to digits`
	digits[1]++       // want `assignment to digits`
	digits[2] += 2    // want `assignment to digits`

	names = nil                      // want `assignment to names`
	names[0] = "carol"               // want `assignment to names`
	names = append(names, "dave")    // want `assignment to names`
	_ = append(names, "erin")        // want `appending to names`
	_ = append(names[:0], "frank")   // want `appending to names`
	_ = append([]string{}, names...) // no diagnostic

	specA = nil                    // want `assignment to specA`
	specB[0] = 0                   // want `assignment to specB`
	groupedA[0] = 1                // want `assignment to groupedA`
	groupedB = append(groupedB, 1) // want `assignment to groupedB`
	specMarked[0] = 1              // want `assignment to specMarked`
	specNotMarked[0] = 1           // no diagnostic
	trailing = nil                 // want `assignment to trailing`
	aliased[0] = 1                 // want `assignment to aliased`

	notMarked = nil           // no diagnostic
	notMarked[0] = 1          // no diagnostic
	notMarkedArray[0] = 1     // want `assignment to notMarkedArray`
	notMarkedArray = [2]int{} // want `assignment to notMarkedArray`
	inferredArray[0] = 1      // want `assignment to inferredArray`
	unmarkedAliased[0] = 1    // want `assignment to unmarkedAliased`
	_ = append(notMarked, 1)  // no diagnostic

	{
		names := []string{}
		names = nil                 // no diagnostic: shadows the package variable
		names[0] = "shadow"         // no diagnostic
		_ = append(names, "shadow") // no diagnostic
	}

	for specB[0] = range []int{1} { // want `assignment to specB`
	}
}
