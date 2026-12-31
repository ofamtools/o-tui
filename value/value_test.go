package value

import (
	"encoding/json"
	"testing"
	"time"
)

func TestFieldsKeepTheirOrderInJSON(t *testing.T) {
	const raw = `{"z":1,"a":[true,"x",null],"m":{"text":"T","tone":""}}`
	var f Fields
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		t.Fatal(err)
	}
	if out, err := json.Marshal(f); err != nil || string(out) != raw {
		t.Errorf("%s comes back as %s (%v)", raw, out, err)
	}
	if got := Find(f, "m").String(); got != "T" {
		t.Errorf("a text with a tone reads %q", got)
	}
}

func TestValuesSortByWhatTheyAre(t *testing.T) {
	now := time.Now()
	for _, c := range [][2]FieldValue{
		{IntOf(9), IntOf(10)}, {FloatOf(1.5), IntOf(2)}, {TimeOf(now), TimeOf(now.Add(time.Second))}, {TextOf("a"), TextOf("B")}, {NullValue(), IntOf(-1)},
	} {
		if Compare(c[0], c[1]) >= 0 || Compare(c[1], c[0]) <= 0 {
			t.Errorf("%v has to stand before %v", c[0], c[1])
		}
	}
}

func TestRefAndEmptyRoundTripJSON(t *testing.T) {
	raw, err := json.Marshal(RefOf(Ref{Kind: "task", ID: "task-1"}))
	if err != nil || string(raw) != `{"kind":"task","id":"task-1"}` {
		t.Fatalf("RefOf marshal = %s, %v", raw, err)
	}
	type prop struct {
		Name    string     `json:"name"`
		Default FieldValue `json:"default,omitzero"`
	}
	for _, tc := range []struct {
		def  FieldValue
		want string
	}{
		{AbsentValue(), `{"name":"p"}`},
		{NullValue(), `{"name":"p","default":null}`},
		{EmptyValue(), `{"name":"p","default":""}`},
		{ListOf(), `{"name":"p","default":[]}`},
	} {
		b, err := json.Marshal(prop{Name: "p", Default: tc.def})
		if err != nil || string(b) != tc.want {
			t.Fatalf("marshal %v = %s (%v), want %s", tc.def, b, err, tc.want)
		}
		var back prop
		if err := json.Unmarshal(b, &back); err != nil || back.Default.Kind() != tc.def.Kind() {
			t.Fatalf("unmarshal %s -> kind %d (%v), want kind %d", b, back.Default.Kind(), err, tc.def.Kind())
		}
	}
}
