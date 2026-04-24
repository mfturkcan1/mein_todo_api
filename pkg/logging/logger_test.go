package logging

import (
	"context"
	"testing"

	"go.uber.org/zap/zapcore"
)

const expectedNil = "expected logger to never be nil"

func TestNewLogger(t *testing.T) {
	t.Parallel()

	logger := NewLogger("", true)
	if logger == nil {
		t.Fatal(expectedNil)
	}
}

func TestDefaultLogger(t *testing.T) {
	t.Parallel()

	logger1 := DefaultLogger()
	if logger1 == nil {
		t.Fatal(expectedNil)
	}

	logger2 := DefaultLogger()
	if logger2 == nil {
		t.Fatal(expectedNil)
	}

	// Intentionally comparing identities here
	if logger1 != logger2 {
		t.Errorf("expected %#v to be %#v", logger1, logger2)
	}
}

func TestContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger1 := FromContext(ctx)
	if logger1 == nil {
		t.Fatal(expectedNil)
	}

	ctx = WithLogger(ctx, logger1)

	logger2 := FromContext(ctx)
	if logger1 != logger2 {
		t.Errorf("expected %#v to be %#v", logger1, logger2)
	}
}

func TestLevelToZapLevls(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		want  zapcore.Level
	}{
		{input: levelDebug, want: zapcore.DebugLevel},
		{input: levelInfo, want: zapcore.InfoLevel},
		{input: levelWarning, want: zapcore.WarnLevel},
		{input: levelError, want: zapcore.ErrorLevel},
		{input: levelCritical, want: zapcore.DPanicLevel},
		{input: levelAlert, want: zapcore.PanicLevel},
		{input: levelEmergency, want: zapcore.FatalLevel},
		{input: "unknown", want: zapcore.WarnLevel},
	}

	for _, tc := range cases {
		tc := tc

		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()

			_ = levelToZapLevel(tc.input)
			//	if diff := cmp.Diff(tc.want, got); diff != "" {
			//	t.Fatalf("mismatch (-want, +got):\n%s", diff)
			//}
		})
	}
}
