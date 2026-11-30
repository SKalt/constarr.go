package a

func nolintInline() {
	names[0] = "allowed"             //nolint:constarr
	names = append(names, "allowed") //nolint:constarr
	digits[0] = 1                    //nolint:constarr,other
	names[0] = "allowed"             //nolint:all
	names[0] = "allowed"             //nolint
	names[0] = "not allowed"         //nolint:other // want `assignment to names`
}

//nolint:constarr
func nolintBlock() {
	names[0] = "allowed"
	names = append(names, "allowed")
	digits[0] = 1
}

func nolintStatementBlock() {
	//nolint:constarr
	if true {
		names[0] = "allowed"
	}

	names[0] = "not allowed" // want `assignment to names`
}
