package dbus

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"tico/internal/tifile"
)

// AMS key codes from TiLP's keys92p.h and keys89.h.
const (
	keyHome  = 8192 + 'Q' // Diamond + Q on the Voyage 200 and TI-92 Plus
	keyClear = 263
	keyNeg   = 173 // Unary negation has a separate key from subtraction.
)

var namedKeys = map[string]uint16{
	"ENTER": 13, "SPACE": 32, "NEG": keyNeg, "DELETE": 257,
	"CLEAR": keyClear, "ESC": 264, "MODE": 266, "HOME": keyHome,
	"F1": 268, "F2": 269, "F3": 270, "F4": 271,
	"F5": 272, "F6": 273, "F7": 274, "F8": 275,
	"LEFT": 337, "UP": 338, "RIGHT": 340, "DOWN": 344,
}

// Keys holds a validated keypress or program invocation.
type Keys struct {
	codes []uint16
}

func Key(name string) (Keys, error) {
	if len(name) == 1 && name[0] >= ' ' && name[0] <= '~' {
		return Keys{[]uint16{uint16(name[0])}}, nil
	}
	code, ok := namedKeys[strings.ToUpper(name)]
	if !ok {
		return Keys{}, fmt.Errorf("unknown key %q", name)
	}
	return Keys{[]uint16{code}}, nil
}

var decimal = regexp.MustCompile(`^-?([0-9]+(\.[0-9]*)?|\.[0-9]+)$`)

// Run validates the entire invocation before any keys can reach the calculator.
func Run(path string, args []string) (Keys, error) {
	folder, name, qualified := strings.Cut(path, `\`)
	if !qualified {
		folder, name = "main", path
	}
	if !tifile.ValidName(folder) || !tifile.ValidName(name) {
		return Keys{}, fmt.Errorf("invalid program path %q", path)
	}
	for i, arg := range args {
		if !decimal.MatchString(arg) {
			return Keys{}, fmt.Errorf("argument %d must be a decimal number", i+1)
		}
	}
	call := folder + `\` + name + "(" + strings.Join(args, ",") + ")"
	// Limit the duration of a remote typing operation.
	if len(call) > 255 {
		return Keys{}, fmt.Errorf("program invocation exceeds 255 characters")
	}
	codes := []uint16{keyHome, keyClear, keyClear}
	for _, c := range call {
		if c == '-' {
			c = keyNeg
		}
		codes = append(codes, uint16(c))
	}
	return Keys{append(codes, 13)}, nil
}

// SendKeys follows TiLP's key pacing. ACKs confirm receipt, not execution.
func (l *Link) SendKeys(keys Keys) error {
	if len(keys.codes) == 0 {
		return fmt.Errorf("empty key sequence")
	}
	if len(keys.codes) > 1 {
		time.Sleep(200 * time.Millisecond)
	}
	for i, code := range keys.codes {
		if code == keyHome && l.id == 0x98 {
			code = 277 // TI-89 has a dedicated Home key.
		}
		// KEY carries the scan code in the length field. Omit it from traces.
		if l.Trace != nil {
			fmt.Fprintln(l.Trace, "-> 08 87 ** **")
		}
		if err := l.writePacket(le.AppendUint16([]byte{8, 0x87}, code)); err != nil {
			return fmt.Errorf("sending key %d: %w (check the calculator before retrying)", i+1, err)
		}
		if _, err := l.expect(ack, true); err != nil {
			return fmt.Errorf("key %d acknowledgment: %w (check the calculator before retrying)", i+1, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if len(keys.codes) > 1 {
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}
