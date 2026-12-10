package picoshare_test

import (
	"testing"

	"codefloe.com/mtlynch/picoshare/picoshare"
)

func TestParseBehindProxy(t *testing.T) {
	for _, tt := range []struct {
		explanation    string
		input          string
		behindExpected bool
		errExpected    bool
	}{
		{
			explanation:    "an unset variable means PicoShare is not behind a proxy",
			input:          "",
			behindExpected: false,
			errExpected:    false,
		},
		{
			explanation:    "true means PicoShare is behind a proxy",
			input:          "true",
			behindExpected: true,
			errExpected:    false,
		},
		{
			explanation:    "1 means PicoShare is behind a proxy",
			input:          "1",
			behindExpected: true,
			errExpected:    false,
		},
		{
			explanation:    "uppercase TRUE means PicoShare is behind a proxy",
			input:          "TRUE",
			behindExpected: true,
			errExpected:    false,
		},
		{
			explanation:    "false means PicoShare is not behind a proxy",
			input:          "false",
			behindExpected: false,
			errExpected:    false,
		},
		{
			explanation:    "0 means PicoShare is not behind a proxy",
			input:          "0",
			behindExpected: false,
			errExpected:    false,
		},
		{
			explanation:    "yes is not a boolean and should return an error",
			input:          "yes",
			behindExpected: false,
			errExpected:    true,
		},
		{
			explanation:    "maybe is not a boolean and should return an error",
			input:          "maybe",
			behindExpected: false,
			errExpected:    true,
		},
	} {
		t.Run(tt.explanation, func(t *testing.T) {
			behind, err := picoshare.ParseBehindProxy(tt.input)
			if got, want := err != nil, tt.errExpected; got != want {
				t.Fatalf("err=%v, wantErr=%v", err, want)
			}
			if got, want := behind, tt.behindExpected; got != want {
				t.Errorf("behind=%v, want=%v", got, want)
			}
		})
	}
}
