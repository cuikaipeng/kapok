package app

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestRubberBandMathContinuity(t *testing.T) {
	dim := elasticMaxStretch
	for _, d := range []float64{-320, -80, -5, 5, 80, 320} {
		over := rubberBand(d, dim)
		back := invRubberBand(over, dim)
		if math.Abs(back-d) > 1e-6 {
			t.Fatalf("invRubberBand(rubberBand(%v)) = %v, want %v", d, back, d)
		}
		// Verify exact C1 slope matches numerical derivative.
		eps := 1e-4
		numSlope := (rubberBand(d+eps, dim) - rubberBand(d-eps, dim)) / (2 * eps)
		gotSlope := rubberSlope(d, dim)
		if math.Abs(numSlope-gotSlope) > 1e-5 {
			t.Fatalf("rubberSlope(%v) = %v, finite diff = %v", d, gotSlope, numSlope)
		}
	}
	if s0 := rubberSlope(0, dim); math.Abs(s0-elasticRubberC) > 1e-9 {
		t.Fatalf("rubberSlope(0) = %v, want %v", s0, elasticRubberC)
	}
}

func TestElasticOverscrollPhysics(t *testing.T) {
	buf := editor.NewBuffer(strings.Repeat("Kapok smooth macOS scrolling line.\n", 120))
	st := &editor.State{
		Buffer:          buf,
		SoftWrap:        true,
		NoScrollPastEnd: true,
		Font:            editor.Font{Size: 14},
		LineHeight:      1.6,
	}

	var ec *elasticController
	view := func() {
		c := ui.Current()
		ec = newElasticController(st, c)
		edEl := editor.View(st)
		ec.edEl = edEl
		edEl.OnScroll(ec.onScroll).Style(s.Width(s.Fill), s.Height(s.Fill))
	}

	tt := ui.NewTester(view, 800, 600)
	center := ui.Point{X: 400, Y: 300}

	// 1. Apple WebKit 10 DIP deadzone: tiny stray edge touches do NOT wobble the view.
	tt.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	tt.SendScroll(center, ui.ScrollEvent{DY: -6, Precise: true, Phase: ui.ScrollMoved})
	if ec.over != 0 {
		t.Fatalf("expected small edge delta (<10 DIPs) to remain rock-solid at 0, got %.2f", ec.over)
	}
	tt.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})

	// 2. Seamless edge-crossing + stiff pull + AppKit 1:1 direct unwind back into content!
	st.SetScrollY(15)
	tt.Frame()
	tt.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	tt.SendScroll(center, ui.ScrollEvent{DY: -165, Precise: true, Phase: ui.ScrollMoved}) // 150 past edge -> 140 past deadzone
	if st.ScrollY() != 0 {
		t.Fatalf("expected ScrollY clamped to 0 on crossing top edge, got %v", st.ScrollY())
	}
	wantOver := rubberBand(140, elasticMaxStretch)
	if math.Abs(ec.over-wantOver) > 0.5 {
		t.Fatalf("expected stiff desktop stretch %.2f on edge crossing, got %.2f", wantOver, ec.over)
	}
	// Pushing back toward content unwinds 1:1 directly without scrolling lines yet.
	beforeUnwind := ec.over
	tt.SendScroll(center, ui.ScrollEvent{DY: 10, Precise: true, Phase: ui.ScrollMoved})
	if st.ScrollY() != 0 || math.Abs(ec.over-(beforeUnwind-10)) > 0.2 {
		t.Fatalf("expected 1:1 direct unwind (want over=%.2f, scrollY=0), got over=%.2f scrollY=%.2f", beforeUnwind-10, ec.over, st.ScrollY())
	}
	// Pushing past 0 spills remaining delta cleanly into content scrolling.
	rem := ec.over
	tt.SendScroll(center, ui.ScrollEvent{DY: float32(rem + 25), Precise: true, Phase: ui.ScrollMoved})
	if ec.over != 0 || math.Abs(st.ScrollY()-25) > 1.0 {
		t.Fatalf("expected reverse spillover into content ScrollY=25, got over=%.2f scrollY=%.2f", ec.over, st.ScrollY())
	}
	// Pull past top again and release -> immediate exponential snap-back with v0 = 0 (zero outward drift!).
	st.SetScrollY(0)
	tt.Frame()
	tt.SendScroll(center, ui.ScrollEvent{DY: -160, Precise: true, Phase: ui.ScrollMoved})
	atRelease := ec.over
	if atRelease <= 10 {
		t.Fatalf("expected stretched state before release, got %.2f", atRelease)
	}
	tt.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	// Right after release (1 frame later), exponential snap-back must strictly decrease immediately (no outward hang!).
	if ec.over >= atRelease {
		t.Fatalf("macOS exponential release must immediately pull back toward 0, before=%.2f after=%.2f", atRelease, ec.over)
	}
	tt.Advance(400 * time.Millisecond)
	if ec.over != 0 || ec.bouncing {
		t.Fatalf("expected crisp exponential snap-back to settle within 400ms, got over=%.3f bouncing=%v", ec.over, ec.bouncing)
	}

	// 3. Trackpad momentum fling into TOP edge: tight, crisp macOS cushion (~10-25px) that
	// returns cleanly to 0 EVEN WHILE trailing decaying macOS momentum ticks keep arriving!
	st.SetScrollY(120)
	tt.Frame()
	for range 3 {
		tt.SendScroll(center, ui.ScrollEvent{DY: -50, Precise: true, Momentum: true})
	}
	if st.ScrollY() != 0 {
		t.Fatalf("expected momentum fling to reach ScrollY=0, got %.2f", st.ScrollY())
	}
	if !ec.bouncing || ec.animV0 <= 0 {
		t.Fatalf("expected exponential bounce running after momentum edge hit (bouncing=%v v0=%.2f)", ec.bouncing, ec.animV0)
	}

	peak := ec.over
	for i := 1; i <= 30; i++ {
		tt.Advance(16 * time.Millisecond)
		if i <= 20 {
			decayDY := -float32(36.0 * math.Pow(0.90, float64(i)))
			tt.SendScroll(center, ui.ScrollEvent{DY: decayDY, Precise: true, Momentum: true})
		}
		if ec.over > peak {
			peak = ec.over
		}
		if ec.over < -0.01 {
			t.Fatalf("exponential rebound must never oscillate below 0, got over=%.3f at step %d", ec.over, i)
		}
	}
	if peak < 8 || peak > 28 {
		t.Fatalf("expected tight macOS NSScrollView momentum peak in [8, 28] DIPs, got %.2f", peak)
	}
	tt.Advance(400 * time.Millisecond)
	if ec.over != 0 || ec.bouncing {
		t.Fatalf("expected momentum bounce to settle cleanly to 0 despite trailing ticks, got over=%.3f bouncing=%v", ec.over, ec.bouncing)
	}

	// 4. Catching content mid-bounce with a new ScrollBegan holds exact visual offset (zero jump).
	tt.SendScroll(center, ui.ScrollEvent{DY: -60, Precise: true, Momentum: true})
	tt.Advance(48 * time.Millisecond)
	caughtAt := ec.over
	if caughtAt <= 4 {
		t.Fatalf("expected mid-bounce offset before catch, got %.2f", caughtAt)
	}
	tt.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	if ec.bouncing || math.Abs(ec.over-caughtAt) > 0.01 {
		t.Fatalf("catching mid-bounce must stop animation at exact pixel %.2f, got over=%.2f bouncing=%v", caughtAt, ec.over, ec.bouncing)
	}
	tt.SendScroll(center, ui.ScrollEvent{DY: -40, Precise: true, Phase: ui.ScrollMoved})
	if ec.over <= caughtAt {
		t.Fatalf("continuing pull after catch must increase over beyond %.2f, got %.2f", caughtAt, ec.over)
	}
	tt.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	tt.Advance(500 * time.Millisecond)
	if ec.over != 0 || ec.bouncing {
		t.Fatalf("expected settle after finger release, got over=%.3f bouncing=%v", ec.over, ec.bouncing)
	}

	// 5. Discrete mouse wheel notch past top edge: subtle, firm micro-detent (~5-12px).
	tt.SendScroll(center, ui.ScrollEvent{DY: -40, Precise: false, Phase: ui.ScrollNoPhase})
	if !ec.bouncing || ec.animV0 <= 0 {
		t.Fatalf("expected mouse wheel edge hit to start crisp detent, bouncing=%v v0=%.2f", ec.bouncing, ec.animV0)
	}
	wheelPeak := ec.over
	for range 25 {
		tt.Advance(16 * time.Millisecond)
		if ec.over > wheelPeak {
			wheelPeak = ec.over
		}
		if ec.over < -0.01 {
			t.Fatalf("mouse wheel bounce must not oscillate past 0, got %.3f", ec.over)
		}
	}
	if wheelPeak < 4 || wheelPeak > 14 {
		t.Fatalf("expected crisp macOS mouse wheel detent peak in [4, 14] DIPs, got %.2f", wheelPeak)
	}
	tt.Advance(300 * time.Millisecond)
	if ec.over != 0 || ec.bouncing {
		t.Fatalf("expected mouse wheel bounce to settle cleanly to 0, got over=%.3f bouncing=%v", ec.over, ec.bouncing)
	}

	// 6. Bottom edge bounce symmetry!
	st.SetScrollY(1e9)
	tt.Frame()
	if st.ScrollY() <= 0 {
		t.Fatalf("expected scrollable document for bottom bounce test")
	}
	tt.SendScroll(center, ui.ScrollEvent{DY: 40, Precise: false, Phase: ui.ScrollNoPhase})
	tt.Advance(48 * time.Millisecond)
	if ec.over >= -3 {
		t.Fatalf("expected negative visual Y shift on bottom bounce, got %.2f", ec.over)
	}
	tt.Advance(400 * time.Millisecond)
	if ec.over != 0 || ec.bouncing {
		t.Fatalf("expected bottom bounce to settle to 0, got over=%.3f bouncing=%v", ec.over, ec.bouncing)
	}
}
