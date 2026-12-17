package appdmg

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func buildAt(t *testing.T, app string, when time.Time) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), "R.dmg")
	if err := Build(Spec{
		Output:           out,
		App:              app,
		ApplicationsLink: true,
		Positions:        map[string]Point{"MyApp.app": {X: 100, Y: 100}},
		Time:             when,
	}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A fixed Time makes the image a function of its inputs, across a gap longer
// than the volume's one-second date resolution.
func TestAFixedTimeMakesTheImageReproducible(t *testing.T) {
	app := sampleApp(t, t.TempDir())
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a := buildAt(t, app, fixed)
	time.Sleep(1100 * time.Millisecond)
	b := buildAt(t, app, fixed)
	if !bytes.Equal(a, b) {
		t.Fatal("two builds with the same Time differ")
	}
}

func TestATimeOutsideTheHFSRangeIsRefused(t *testing.T) {
	app := sampleApp(t, t.TempDir())
	for _, when := range []time.Time{
		time.Date(1903, 12, 31, 23, 59, 59, 0, time.UTC),
		time.Date(2040, 2, 7, 0, 0, 0, 0, time.UTC),
	} {
		err := Build(Spec{Output: filepath.Join(t.TempDir(), "R.dmg"), App: app, Time: when})
		if err == nil {
			t.Fatalf("%s accepted", when)
		}
	}
	// The edges are accepted.
	for _, when := range []time.Time{hfsMin, hfsMax.Add(-time.Second)} {
		if err := Build(Spec{Output: filepath.Join(t.TempDir(), "R.dmg"), App: app, Time: when}); err != nil {
			t.Fatalf("%s refused: %v", when, err)
		}
	}
}

// The control: with no Time the dates are the wall clock's, so the test above
// cannot pass by the dates being ignored.
func TestNoTimeTakesTheWallClock(t *testing.T) {
	app := sampleApp(t, t.TempDir())
	a := buildAt(t, app, time.Time{})
	time.Sleep(1100 * time.Millisecond)
	b := buildAt(t, app, time.Time{})
	if bytes.Equal(a, b) {
		t.Fatal("builds a second apart are identical: the control measures nothing")
	}
}
