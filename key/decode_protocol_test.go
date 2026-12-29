package key

import (
	"bytes"
	"testing"
)

func TestDecodeShiftEnterAndAltEnterEncodings(t *testing.T) {
	cases := []struct {
		label string
		raw   []byte
		want  string
		runeW rune
	}{
		{"kitty shift+enter", []byte("\x1b[13;2u"), "shift+enter", 0},
		{"kitty shift+enter press", []byte("\x1b[13;2:1u"), "shift+enter", 0},
		{"kitty shift+enter repeat", []byte("\x1b[13;2:2u"), "shift+enter", 0},
		{"kitty shift+enter shifted-cp", []byte("\x1b[13:13;2u"), "shift+enter", 0},
		{"kitty shift+enter base-layout", []byte("\x1b[13::13;2:1u"), "shift+enter", 0},
		{"kitty shift+enter capslock", []byte("\x1b[13;66u"), "shift+enter", 0},
		{"kitty shift+enter numlock", []byte("\x1b[13;130u"), "shift+enter", 0},
		{"kitty shift+kp_enter", []byte("\x1b[57414;2u"), "shift+enter", 0},
		{"kitty shift+lf", []byte("\x1b[10;2u"), "shift+enter", 0},
		{"kitty shift+lf press", []byte("\x1b[10;2:1u"), "shift+enter", 0},
		{"modifyOtherKeys shift+enter", []byte("\x1b[27;2;13~"), "shift+enter", 0},
		{"modifyOtherKeys shift+lf", []byte("\x1b[27;2;10~"), "shift+enter", 0},
		{"kitty shift+enter release", []byte("\x1b[13;2:3u"), "release:shift+enter", 0},
		{"legacy alt+enter cr", []byte{0x1b, '\r'}, "alt+enter", 0},
		{"legacy alt+enter lf", []byte{0x1b, '\n'}, "alt+enter", 0},
		{"kitty alt+enter", []byte("\x1b[13;3u"), "alt+enter", 0},
		{"kitty alt+enter press", []byte("\x1b[13;3:1u"), "alt+enter", 0},
		{"kitty alt+kp_enter", []byte("\x1b[57414;3u"), "alt+enter", 0},
		{"kitty alt+lf", []byte("\x1b[10;3u"), "alt+enter", 0},
		{"modifyOtherKeys alt+enter", []byte("\x1b[27;3;13~"), "alt+enter", 0},
		{"modifyOtherKeys alt+lf", []byte("\x1b[27;3;10~"), "alt+enter", 0},
		{"kitty plain enter", []byte("\x1b[13u"), "enter", 0},
		{"kitty kp_enter", []byte("\x1b[57414u"), "enter", 0},
		{"kitty esc", []byte("\x1b[27u"), "esc", 0},
		{"kitty tab", []byte("\x1b[9u"), "tab", 0},
		{"kitty shift+tab", []byte("\x1b[9;2u"), "backtab", 0},
		{"kitty shift+tab press", []byte("\x1b[9;2:1u"), "backtab", 0},
		{"modifyOtherKeys shift+tab", []byte("\x1b[27;2;9~"), "backtab", 0},
		{"kitty ctrl+underscore shifted", []byte("\x1b[45:95;6u"), "ctrl+_", 0},
		{"kitty ctrl+underscore direct", []byte("\x1b[95;5u"), "ctrl+_", 0},
		{"modifyOtherKeys ctrl+underscore", []byte("\x1b[27;6;95~"), "ctrl+_", 0},
		{"kitty space capslock keeps rune", []byte("\x1b[32;65u"), "space", ' '},
		{"kitty shift+space inserts space", []byte("\x1b[32;2u"), "shift+space", ' '},
		{"kitty shift+space press inserts space", []byte("\x1b[32;2:1u"), "shift+space", ' '},
		{"kitty shift+space capslock inserts space", []byte("\x1b[32;66u"), "shift+space", ' '},
		{"modifyOtherKeys shift+space inserts space", []byte("\x1b[27;2;32~"), "shift+space", ' '},
		{"kitty shift+space release drops rune", []byte("\x1b[32;2:3u"), "release:shift+space", 0},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			keys := DecodeKeys(tc.raw)
			if len(keys) != 1 {
				t.Fatalf("DecodeKeys(%q) returned %d keys: %+v", tc.raw, len(keys), keys)
			}
			if keys[0].Name != tc.want || keys[0].Rune != tc.runeW {
				t.Fatalf("DecodeKeys(%q) = {Name:%q Rune:%q}, want {Name:%q Rune:%q}",
					tc.raw, keys[0].Name, keys[0].Rune, tc.want, tc.runeW)
			}
		})
	}
}

func TestKeyLegacyRawForPTYMultiplexing(t *testing.T) {
	cases := []struct {
		label string
		raw   []byte
		want  []byte
	}{
		{"kitty esc -> 0x1b", []byte("\x1b[27u"), []byte{0x1b}},
		{"kitty enter -> CR", []byte("\x1b[13u"), []byte{'\r'}},
		{"kitty tab -> TAB", []byte("\x1b[9u"), []byte{'\t'}},
		{"kitty shift+tab -> CSI Z", []byte("\x1b[9;2u"), []byte("\x1b[Z")},
		{"modifyOtherKeys shift+tab -> CSI Z", []byte("\x1b[27;2;9~"), []byte("\x1b[Z")},
		{"kitty backspace -> DEL", []byte("\x1b[127u"), []byte{0x7f}},
		{"kitty ctrl+c -> 0x03", []byte("\x1b[99;5u"), []byte{0x03}},
		{"modifyOtherKeys ctrl+c -> 0x03", []byte("\x1b[27;5;99~"), []byte{0x03}},
		{"kitty ctrl+a -> 0x01", []byte("\x1b[97;5u"), []byte{0x01}},
		{"kitty ctrl+space -> 0x00", []byte("\x1b[32;5u"), []byte{0x00}},
		{"kitty shift+space -> space", []byte("\x1b[32;2u"), []byte{' '}},
		{"modifyOtherKeys shift+space -> space", []byte("\x1b[27;2;32~"), []byte{' '}},
		{"kitty ctrl+_ -> 0x1f", []byte("\x1b[45:95;6u"), []byte{0x1f}},
		{"kitty alt+enter -> ESC CR", []byte("\x1b[13;3u"), []byte{0x1b, '\r'}},
		{"kitty alt+b -> ESC b", []byte("\x1b[98;3u"), []byte{0x1b, 'b'}},
		{"kitty alt+backspace -> ESC DEL", []byte("\x1b[127;3u"), []byte{0x1b, 0x7f}},
		{"kitty shift+enter -> CR (safe for legacy PTYs)", []byte("\x1b[13;2u"), []byte{'\r'}},
		{"modifyOtherKeys shift+enter -> CR (safe for legacy PTYs)", []byte("\x1b[27;2;13~"), []byte{'\r'}},
		{"kitty release dropped", []byte("\x1b[13;2:3u"), nil},
		{"legacy ctrl+c unchanged", []byte{0x03}, []byte{0x03}},
		{"arrow unchanged", []byte("\x1b[A"), []byte("\x1b[A")},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			keys := DecodeKeys(tc.raw)
			if len(keys) != 1 {
				t.Fatalf("DecodeKeys(%q) = %+v", tc.raw, keys)
			}
			got := keys[0].LegacyRaw()
			if !bytes.Equal(got, tc.want) {
				t.Fatalf("LegacyRaw(%q -> %q) = %x, want %x", tc.raw, keys[0].Name, got, tc.want)
			}
		})
	}
}

func TestDecodeCtrlLeftBracketAsEsc(t *testing.T) {
	cases := []struct {
		label string
		raw   []byte
		want  string
	}{
		{"kitty ctrl+[", []byte("\x1b[91;5u"), "esc"},
		{"kitty ctrl+[ press", []byte("\x1b[91;5:1u"), "esc"},
		{"kitty ctrl+[ repeat", []byte("\x1b[91;5:2u"), "esc"},
		{"kitty ctrl+[ alternate shifted", []byte("\x1b[91:123;5u"), "esc"},
		{"kitty ctrl+[ capslock", []byte("\x1b[91;69u"), "esc"},
		{"kitty ctrl+[ numlock", []byte("\x1b[91;133u"), "esc"},
		{"modifyOtherKeys ctrl+[", []byte("\x1b[27;5;91~"), "esc"},
		{"kitty ctrl+[ release", []byte("\x1b[91;5:3u"), "release:esc"},
		{"kitty ctrl+shift+[ stays distinct", []byte("\x1b[91;6u"), "ctrl+shift+["},
		{"kitty ctrl+alt+[ stays distinct", []byte("\x1b[91;7u"), "ctrl+alt+["},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			keys := DecodeKeys(tc.raw)
			if len(keys) != 1 || keys[0].Name != tc.want {
				t.Fatalf("DecodeKeys(%q) = %+v, want Name=%q", tc.raw, keys, tc.want)
			}
		})
	}
}

func TestCtrlLeftBracketRawForAndLegacyRaw(t *testing.T) {
	const claude = 1 | 4
	const nvim = 1 | 2

	keys := DecodeKeys([]byte("\x1b[91;5u"))
	if len(keys) != 1 {
		t.Fatalf("DecodeKeys returned %d keys", len(keys))
	}
	k := keys[0]
	if !bytes.Equal(k.LegacyRaw(), []byte{0x1b}) {
		t.Fatalf("LegacyRaw = %x, want 1b", k.LegacyRaw())
	}
	if got := string(k.RawFor(Protocol{})); got != "\x1b" {
		t.Fatalf("RawFor(legacy) = %q, want ESC", got)
	}
	if got := string(k.RawFor(Protocol{Kitty: claude})); got != "\x1b[27u" {
		t.Fatalf("RawFor(kitty claude) = %q, want \\x1b[27u", got)
	}
	if got := string(k.RawFor(Protocol{Modify: 2})); got != "\x1b" {
		t.Fatalf("RawFor(modify=2) = %q, want ESC", got)
	}

	rel := DecodeKeys([]byte("\x1b[91;5:3u"))[0]
	if rel.LegacyRaw() != nil {
		t.Fatalf("release LegacyRaw = %x, want nil", rel.LegacyRaw())
	}
	if got := string(rel.RawFor(Protocol{Kitty: nvim})); got != "\x1b[27;1:3u" {
		t.Fatalf("release RawFor(nvim) = %q, want \\x1b[27;1:3u", got)
	}
}

func TestDecodeCtrlRVariants(t *testing.T) {
	const claude = 1 | 4
	cases := []struct {
		seq     []byte
		wantRaw string
	}{
		{[]byte{0x12}, "\x1b[114;5u"},
		{[]byte("\x1b[114;5u"), "\x1b[114;5u"},
		{[]byte("\x1b[114;5:1u"), "\x1b[114;5u"},
		{[]byte("\x1b[114;69u"), "\x1b[114;69u"},
		{[]byte("\x1b[114:82;5u"), "\x1b[114;5u"},
		{[]byte("\x1b[27;5;114~"), "\x1b[114;5u"},
	}
	for _, tc := range cases {
		keys := DecodeKeys(tc.seq)
		if len(keys) != 1 || keys[0].Name != "ctrl+r" {
			t.Fatalf("DecodeKeys(%q) = %+v, want ctrl+r", tc.seq, keys)
		}
		if !bytes.Equal(keys[0].LegacyRaw(), []byte{0x12}) {
			t.Fatalf("LegacyRaw(%q) = %x, want 12", tc.seq, keys[0].LegacyRaw())
		}
		if got := string(keys[0].RawFor(Protocol{Kitty: claude})); got != tc.wantRaw {
			t.Fatalf("RawFor(%q, claude) = %q, want %q", tc.seq, got, tc.wantRaw)
		}
	}
}

func TestParseKeyParityExtensions(t *testing.T) {
	cases := []struct {
		token string
		want  string
	}{
		{"ctrl+[", "esc"},
		{"ctrl+space", "ctrl+space"},
		{"ctrl+backspace", "ctrl+backspace"},
		{`ctrl+\`, `ctrl+\`},
		{"ctrl+]", "ctrl+]"},
		{"ctrl+^", "ctrl+^"},
		{"insert", "insert"},
		{"f1", "f1"},
		{"f12", "f12"},
		{"f14", "f14"},
		{"f16", "f16"},
		{"f20", "f20"},
	}
	for _, tc := range cases {
		k, err := ParseKey(tc.token)
		if err != nil {
			t.Fatalf("ParseKey(%q) error: %v", tc.token, err)
		}
		if k.Name != tc.want {
			t.Fatalf("ParseKey(%q).Name = %q, want %q", tc.token, k.Name, tc.want)
		}
		decoded := DecodeKeys(k.Raw)
		if len(decoded) != 1 || decoded[0].Name != tc.want {
			t.Fatalf("round-trip DecodeKeys(ParseKey(%q).Raw) = %+v, want %q", tc.token, decoded, tc.want)
		}
	}
}
