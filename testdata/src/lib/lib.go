package lib

//constarr:immutable
var Array = [2]int{1, 2} // want Array:"constarr:immutable"

//constarr:immutable
var Slice = []int{1, 2} // want Slice:"constarr:immutable"

var Mutable = []int{1, 2}
var AutoArray = [...]int{3, 4} // want AutoArray:"constarr:immutable"
