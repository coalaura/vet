package rules

type namedCase struct {
	Name string
}

func (namedCase) wrappedMethod(
	value string,
) { // want `function parameters span multiple lines`
	_ = value
}

var packageFirst int
var packageSecond int // want `consecutive var declarations`

func wrappedFunction(
	value string,
) { // want `function parameters span multiple lines`
	_ = value
}

func violations(lookup map[string]int) {
	const width = 0.25 // want `function-local const`

	type local struct{ Name string } // want `function-local type` `struct declaration has fields`

	var payload struct { // want `anonymous struct type`
		Name string
	}

	var localFirst int
	var localSecond int // want `consecutive var declarations`

	wantMain, wantOffhand := int32(3), int32(4) // want `chained assignment`

	if err := work(); err != nil { // want `initializer in if statement`
		_ = err
	}

	switch mode := width; mode { // want `initializer in switch statement`
	default:
	}

	for name := range map[string]namedCase{"first": {}} { // want `composite literal in range position`
		_ = name
	}

	_ = payload
	_ = lookup
	_ = localFirst
	_ = localSecond
	_ = wantMain
	_ = wantOffhand
}

func allowed(lookup map[string]int, value any, values []int, firstIndex, secondIndex int) {
	if count, ok := lookup["key"]; ok {
		_ = count
	}

	if text, ok := value.(string); ok {
		_ = text
	}

	set := map[string]struct{}{"first": {}}
	first, second := pair()
	values[firstIndex], values[secondIndex] = values[secondIndex], values[firstIndex]

	var (
		third  int
		fourth int
	)

	_ = set
	_ = first
	_ = second
	_ = third
	_ = fourth
}

func (namedCase) compactMethod(value string) {
	_ = value
}

func work() error {
	return nil
}

func pair() (int, int) {
	return 0, 0
}
