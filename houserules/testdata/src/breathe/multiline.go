package breathe

import "fmt"

type dict map[string]any

type restoreMedia struct {
	erase    dict
	recovery dict
}

func multilineStruct() {
	current := request{
		Package:   "example",
		RunTarget: "build",
	}
	// want `missing blank line after multiline struct literal`
	// Use the configured target.
	println(current.RunTarget)
}

func multilineStructBeforeReturn() *request {
	current := &request{
		Package: "example",
	}
	return current // want `missing blank line after multiline struct literal`
}

func multilineMap(media *restoreMedia) {
	media.erase["Manifest"] = dict{
		"A": dict{"Info": dict{"IsEarlyAccessFirmware": true}},
		"B": dict{"Info": dict{"IsFUDFirmware": true}},
	}
	media.recovery["Manifest"] = dict{"R": dict{"Info": dict{"IsFUDFirmware": true}}} // want `missing blank line after multiline map literal`
	work()
}

func multilineCall(files map[string][]byte, version string) {
	files["dist"] = []byte(fmt.Sprintf(`<installer>
<version>%s</version>
</installer>`, version))
	work() // want `missing blank line after multiline function call`
}

func multilineCallBeforeCondition() {
	result := fmt.Sprintf(
		"%d",
		something(),
	)
	if result != "" { // want `missing blank line after multiline function call`
		work()
	}
}

func standaloneMultilineCall() {
	println(
		"first",
		"second",
	)
	work() // want `missing blank line after multiline function call`
}

func allowedMultilineBoundaries(value int) {
	current := request{
		Package: "example",
	}

	// Already separated.
	println(current.Package)

	switch value {
	case 1:
		println(
			"first",
			"second",
		)
	default:
		_ = request{
			Package: "other",
		}
	}

	println(
		"done",
	)
}

func unrelatedMultilineExpressions() {
	_ = request{Package: "example"}
	work()
	_ = []string{
		fmt.Sprint(1),
		fmt.Sprint(2),
	}
	work()
	_ = []byte(`first
second`)
	work()
}
