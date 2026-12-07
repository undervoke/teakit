package teakit

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Key is a key combination as macOS knows it, written
// [fn+][ctrl+][option+][shift+][cmd+]name with the modifiers in that order,
// such as ctrl+tab, cmd+comma, or fn+h. The names are positions on an ANSI
// keyboard, so a key does not depend on the input source; fn is the Globe key.
type Key struct {
	// Value is the key as written.
	Value string
	// Name is its position: a-z, 0-9, minus, comma, return, f5, keypad0, and
	// so on.
	Name string
	// Code is its macOS virtual key code.
	Code int
	// Flags are its macOS modifier flags, with Globe for the keys macOS always
	// marks with it.
	Flags int
	// Char is the character it types unshifted, or 65535.
	Char int
}

// The macOS modifier flags.
const (
	flagShift   = 0x20000
	flagControl = 0x40000
	flagOption  = 0x80000
	flagCommand = 0x100000
	flagGlobe   = 0x800000
)

var modifiers = []struct {
	flag   int
	name   string
	symbol string
}{
	{flagGlobe, "fn", "🌐"},
	{flagControl, "ctrl", "⌃"},
	{flagOption, "option", "⌥"},
	{flagShift, "shift", "⇧"},
	{flagCommand, "cmd", "⌘"},
}

type keyName struct {
	name  string
	code  int
	glyph string
}

var keyNames = []keyName{
	{"a", 0, "A"}, {"s", 1, "S"}, {"d", 2, "D"}, {"f", 3, "F"}, {"h", 4, "H"}, {"g", 5, "G"},
	{"z", 6, "Z"}, {"x", 7, "X"}, {"c", 8, "C"}, {"v", 9, "V"}, {"section", 10, "§"}, {"b", 11, "B"},
	{"q", 12, "Q"}, {"w", 13, "W"}, {"e", 14, "E"}, {"r", 15, "R"}, {"y", 16, "Y"}, {"t", 17, "T"},
	{"1", 18, "1"}, {"2", 19, "2"}, {"3", 20, "3"}, {"4", 21, "4"}, {"6", 22, "6"}, {"5", 23, "5"},
	{"equal", 24, "="}, {"9", 25, "9"}, {"7", 26, "7"}, {"minus", 27, "-"}, {"8", 28, "8"}, {"0", 29, "0"},
	{"rightbracket", 30, "]"}, {"o", 31, "O"}, {"u", 32, "U"}, {"leftbracket", 33, "["},
	{"i", 34, "I"}, {"p", 35, "P"}, {"return", 36, "↩"}, {"l", 37, "L"}, {"j", 38, "J"},
	{"quote", 39, "'"}, {"k", 40, "K"}, {"semicolon", 41, ";"}, {"backslash", 42, `\`},
	{"comma", 43, ","}, {"slash", 44, "/"}, {"n", 45, "N"}, {"m", 46, "M"}, {"period", 47, "."},
	{"tab", 48, "⇥"}, {"space", 49, "Space"}, {"grave", 50, "`"}, {"delete", 51, "⌫"}, {"esc", 53, "⎋"},
	{"f17", 64, "F17"}, {"keypaddecimal", 65, "Num."}, {"keypadmultiply", 67, "Num*"},
	{"keypadplus", 69, "Num+"}, {"keypadclear", 71, "⌧"}, {"keypaddivide", 75, "Num/"},
	{"keypadenter", 76, "⌤"}, {"keypadminus", 78, "Num-"}, {"f18", 79, "F18"}, {"f19", 80, "F19"},
	{"keypadequal", 81, "Num="}, {"keypad0", 82, "Num0"}, {"keypad1", 83, "Num1"},
	{"keypad2", 84, "Num2"}, {"keypad3", 85, "Num3"}, {"keypad4", 86, "Num4"},
	{"keypad5", 87, "Num5"}, {"keypad6", 88, "Num6"}, {"keypad7", 89, "Num7"}, {"f20", 90, "F20"},
	{"keypad8", 91, "Num8"}, {"keypad9", 92, "Num9"}, {"yen", 93, "¥"}, {"underscore", 94, "_"},
	{"keypadcomma", 95, "Num,"}, {"f5", 96, "F5"}, {"f6", 97, "F6"}, {"f7", 98, "F7"},
	{"f3", 99, "F3"}, {"f8", 100, "F8"}, {"f9", 101, "F9"}, {"eisu", 102, "英数"}, {"f11", 103, "F11"},
	{"kana", 104, "かな"}, {"f13", 105, "F13"}, {"f16", 106, "F16"}, {"f14", 107, "F14"},
	{"f10", 109, "F10"}, {"f12", 111, "F12"}, {"f15", 113, "F15"}, {"help", 114, "Help"},
	{"home", 115, "↖"}, {"pageup", 116, "⇞"}, {"forwarddelete", 117, "⌦"}, {"f4", 118, "F4"},
	{"end", 119, "↘"}, {"f2", 120, "F2"}, {"pagedown", 121, "⇟"}, {"f1", 122, "F1"},
	{"left", 123, "←"}, {"right", 124, "→"}, {"down", 125, "↓"}, {"up", 126, "↑"},
}

// keyAliases are other names ParseKey reads.
var keyAliases = map[string]string{
	"enter": "return", "escape": "esc", "backspace": "delete", "pgup": "pageup", "pgdn": "pagedown",
	"backtick": "grave", "-": "minus", "=": "equal", "[": "leftbracket", "]": "rightbracket",
	`\`: "backslash", ";": "semicolon", "'": "quote", "`": "grave", ",": "comma", ".": "period",
	"/": "slash",
}

func lookupKey(match func(keyName) bool) (keyName, bool) {
	for _, k := range keyNames {
		if match(k) {
			return k, true
		}
	}
	return keyName{}, false
}

// function reports f1 to f20.
func function(name string) bool {
	n, err := strconv.Atoi(strings.TrimPrefix(name, "f"))
	return err == nil && name == "f"+strconv.Itoa(n) && n >= 1 && n <= 20
}

// globed reports a key that macOS marks with the Globe flag, held or not.
func globed(name string) bool {
	switch name {
	case "help", "home", "end", "pageup", "pagedown", "forwarddelete", "left", "right", "down", "up":
		return true
	}
	return function(name)
}

func makeKey(k keyName, flags int) Key {
	key := Key{Name: k.name, Code: k.code, Char: 65535}
	for _, m := range modifiers {
		if flags&m.flag != 0 {
			key.Value += m.name + "+"
		}
	}
	key.Value += k.name
	if globed(k.name) {
		flags |= flagGlobe
	}
	key.Flags = flags
	char := ""
	switch {
	case len(k.name) == 1:
		char = k.name
	case k.name == "space":
		char = " "
	case len(k.glyph) == 1:
		char = k.glyph
	case strings.HasPrefix(k.glyph, "Num") && len(k.glyph) == 4:
		char = k.glyph[3:]
	}
	if char != "" {
		key.Char = int(char[0])
	}
	return key
}

// ParseKey reads a key in any modifier order and case, with common aliases
// such as command+enter.
func ParseKey(text string) (Key, error) {
	text = strings.ToLower(strings.NewReplacer(" ", "", "\t", "").Replace(text))
	flags, rest := 0, text
	for strings.Contains(rest, "+") {
		part, after, _ := strings.Cut(rest, "+")
		switch part {
		case "fn", "globe":
			flags |= flagGlobe
		case "ctrl", "control":
			flags |= flagControl
		case "option", "opt", "alt":
			flags |= flagOption
		case "shift":
			flags |= flagShift
		case "cmd", "command":
			flags |= flagCommand
		case "":
			// A + of its own leaves no key.
			after = ""
		default:
			return Key{}, fmt.Errorf("No modifier is called '%s'.", part)
		}
		rest = after
	}
	switch rest {
	case "":
		return Key{}, errors.New("Type a key, such as ctrl+option+f5.")
	case "fn", "globe", "ctrl", "control", "option", "opt", "alt", "shift", "cmd", "command":
		return Key{}, errors.New("A modifier needs a key to go with it.")
	}
	if alias, ok := keyAliases[rest]; ok {
		rest = alias
	}
	k, ok := lookupKey(func(k keyName) bool { return k.name == rest })
	if !ok {
		return Key{}, fmt.Errorf("No key is called '%s'.", rest)
	}
	return makeKey(k, flags), nil
}

// DecodeKey reads a key from a macOS virtual key code and modifier flags,
// leaving Globe out of the value for the keys macOS always marks with it.
func DecodeKey(code, flags int) (Key, error) {
	k, ok := lookupKey(func(k keyName) bool { return k.code == code })
	if !ok {
		return Key{}, errors.New("This key cannot be used.")
	}
	flags &= flagShift | flagControl | flagOption | flagCommand | flagGlobe
	if globed(k.name) {
		flags &^= flagGlobe
	}
	return makeKey(k, flags), nil
}

// FormatKey shows a key as written, or modifiers alone, with the symbols of
// macOS, such as ⌃⌥F5; other text stays as it is. Keys joined with " | "
// show separated by ", ".
func FormatKey(text string) string {
	keys := splitKeys(text)
	for k, key := range keys {
		keys[k] = formatKey(key)
	}
	return strings.Join(keys, ", ")
}

// splitKeys returns the keys joined in text with " | ".
func splitKeys(text string) []string { return strings.Split(text, keySeparator) }

const keySeparator = " | "

func formatKey(text string) string {
	flags, rest := 0, text
	for rest != "" {
		part, after, more := strings.Cut(rest, "+")
		flag := 0
		for _, m := range modifiers {
			if part == m.name {
				flag = m.flag
			}
		}
		if flag == 0 {
			break
		}
		flags |= flag
		if rest = ""; more {
			rest = after
		}
	}
	glyph := ""
	if rest != "" {
		k, ok := lookupKey(func(k keyName) bool { return k.name == rest })
		if !ok {
			return text
		}
		glyph = k.glyph
	} else if flags == 0 {
		return text
	}
	var symbols strings.Builder
	for _, m := range modifiers {
		if flags&m.flag != 0 {
			symbols.WriteString(m.symbol)
		}
	}
	return symbols.String() + glyph
}

// usable reports why a key cannot be entered: one that types a character
// needs a modifier that keeps it from doing so, and f1 to f20 stand alone,
// as do the keys that move by page or to an end, which type nothing.
func usable(k Key) error {
	v := k.Value
	switch {
	case strings.Contains(v, "ctrl+"), strings.Contains(v, "option+"), strings.Contains(v, "cmd+"):
		return nil
	case function(k.Name) && (v == k.Name || v == "shift+"+k.Name):
		return nil
	case v == "home", v == "end", v == "pageup", v == "pagedown":
		return nil
	case globed(k.Name):
		return errors.New("Hold Control, Option, or Command with this key.")
	case !strings.HasPrefix(v, "fn+"):
		return errors.New("Hold Control, Option, Command, or Globe with this key.")
	}
	return nil
}
