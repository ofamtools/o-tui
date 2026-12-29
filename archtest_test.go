package archtest_test

import (
	"testing"

	"ofam.dev/o-archtest"
)

func TestEncapsulation(t *testing.T) {
	var registry map[string][]string
	v1, err := archtest.CheckStatefulStructs(".", registry)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := archtest.CheckPrivateAccess(".", registry)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range append(v1, v2...) {
		t.Errorf("%s:%d [%s] %s", v.File, v.Line, v.Rule, v.Message)
	}
}
