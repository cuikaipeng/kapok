package app

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Exact macOS NSScrollView / WebKit (ScrollingEffectsController + ScrollAnimationRubberBand)
// and Chromium-Mac (ElasticOverscrollControllerExponential) elastic overscroll model:
//
//	x(t) = (x0 + elasticAmplitude * v0 * t) * exp(-elasticDecayRate * t)
//
// Unlike an iOS UIScrollView 2nd-order critically-damped spring (which hangs at dx/dt = 0
// when releasing fingers), macOS NSScrollView decays exponentially straight back to 0 on
// release (v0 = 0 => x(t) = x0 * exp(-λt)), giving a firmer, tighter, crisper desktop feel
// matching CotEditor and native AppKit text views.
const (
	// Stiff macOS desktop trackpad hyperbolic stretch curve (mirrors AppKit's
	// _NSHyperbolicElasticDeltaForReboundDelta with firm desktop resistance).
	elasticRubberC    = 0.16
	elasticMaxStretch = 140.0

	// Minimum raw overscroll delta (DIPs) before stretching starts (exact WebKit /
	// Chromium macOS kRubberbandMinimumRequiredDeltaBeforeStretch = 10), keeping
	// the top and bottom edges rock-solid against tiny stray finger tremors.
	elasticDeadzone = 10.0

	// Exponential bounce & snap-back parameters (Apple/Chromium-Mac model tuned crisp):
	//   - Peaks at t = 1 / 14.5 ≈ 69ms on momentum impact
	//   - Snaps straight home in ~240–280ms with zero floaty hang and zero ringing
	//   - Momentum peak = (0.20 / (e * 14.5)) * v0 ≈ 0.00507 * v0 (~10-24px crisp cushion)
	elasticDecayRate    = 14.5
	elasticAmplitude    = 0.20
	elasticMaxBounceVel = 4800.0

	// Completion guards (matching WebKit ScrollAnimationRubberBand.mm).
	elasticMinAnimTime = 24 * time.Millisecond
	elasticSettlePos   = 0.25

	// Rolling velocity window (WebKit scrollVelocityZeroingTimeout = 100ms).
	elasticVelWindow = 90 * time.Millisecond
	elasticVelStale  = 100 * time.Millisecond
)

type velSample struct {
	at    time.Time
	delta float64 // visual Y delta (-ev.DY)
}

// velTracker estimates instantaneous scroll velocity (DIPs/s in visual Y direction)
// from recent scroll deltas using the window's monotonic clock.
type velTracker struct {
	samples [16]velSample
	n       int
}

func (v *velTracker) reset() {
	v.n = 0
}

func (v *velTracker) prune(now time.Time) {
	cutoff := now.Add(-elasticVelWindow)
	keep := 0
	for i := 0; i < v.n; i++ {
		if !v.samples[i].at.Before(cutoff) {
			v.samples[keep] = v.samples[i]
			keep++
		}
	}
	v.n = keep
}

func (v *velTracker) add(now time.Time, delta float64) {
	v.prune(now)
	// Reset history when scroll direction flips so prior opposite-direction deltas
	// never cancel out a fresh flick's velocity.
	if v.n > 0 && delta != 0 && ((v.samples[v.n-1].delta > 0 && delta < 0) || (v.samples[v.n-1].delta < 0 && delta > 0)) {
		v.n = 0
	}
	if v.n == len(v.samples) {
		copy(v.samples[:], v.samples[1:])
		v.n--
	}
	v.samples[v.n] = velSample{at: now, delta: delta}
	v.n++
}

func (v *velTracker) velocity(now time.Time) float64 {
	if v.n == 0 {
		return 0
	}
	last := v.samples[v.n-1]
	if now.Sub(last.at) > elasticVelStale {
		return 0
	}
	v.prune(now)
	if v.n == 0 {
		return 0
	}
	var sum float64
	for i := 0; i < v.n; i++ {
		sum += v.samples[i].delta
	}
	if v.n == 1 {
		return sum * 60.0
	}
	span := v.samples[v.n-1].at.Sub(v.samples[0].at).Seconds()
	// Guard against tiny phase-transition gaps inflating velocity.
	minSpan := float64(v.n-1) * 0.008
	if span < minSpan {
		span = minSpan
	}
	effSpan := span * float64(v.n) / float64(v.n-1)
	return sum / effSpan
}

// rubberBand applies a stiff macOS desktop hyperbolic resistance curve.
func rubberBand(d, dim float64) float64 {
	if dim <= 0 || d == 0 {
		return 0
	}
	a := math.Abs(d)
	r := (1.0 - 1.0/(a*elasticRubberC/dim+1.0)) * dim
	if d < 0 {
		return -r
	}
	return r
}

// invRubberBand is the exact inverse of rubberBand, letting fingers catch
// mid-bounce content at the exact pixel where it sits with zero jump.
func invRubberBand(over, dim float64) float64 {
	if dim <= 0 || over == 0 {
		return 0
	}
	a := math.Min(math.Abs(over), dim*0.95)
	r := (dim / elasticRubberC) * (1.0/(1.0-a/dim) - 1.0)
	if over < 0 {
		return -r
	}
	return r
}

// rubberSlope is the exact derivative d(rubberBand)/d(raw).
func rubberSlope(raw, dim float64) float64 {
	if dim <= 0 {
		return 0
	}
	k := math.Abs(raw)*elasticRubberC/dim + 1.0
	return elasticRubberC / (k * k)
}

func clampF64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// elasticController implements macOS NSScrollView / CotEditor-style taut rubber-band
// overscroll and exponential rebound directly on an editor.View.
type elasticController struct {
	st      *editor.State
	edEl    ui.Element
	nowFn   func() time.Time
	overSig *ui.Signal[float32]
	loop    *ui.FrameLoop

	over           float64 // visual Y translation (+ pulled past top, - pulled past bottom)
	raw            float64 // virtual finger force past edge while fingers are down
	pendingDead    float64 // accumulated edge delta below elasticDeadzone (10 DIPs)
	inGesture      bool
	wasMomentum    bool
	bouncing       bool
	animStart      time.Time
	animX0         float64
	animV0         float64
	momentumDir    int // +1 top bounce consumed momentum, -1 bottom bounce consumed momentum
	lastMomentumAt time.Time
	vt             velTracker
}

func newElasticController(st *editor.State, c *ui.Context) *elasticController {
	ec := &elasticController{
		st:      st,
		nowFn:   c.Now,
		overSig: ui.NewSignal(float32(0)),
	}
	ec.loop = ui.OnFrame(ec.step)
	ec.loop.Stop()
	return ec
}

func (ec *elasticController) viewportDim() float64 {
	return elasticMaxStretch
}

func (ec *elasticController) scrollBounds() (curY, maxY, dim float64) {
	curY = ec.st.ScrollY()
	vh := ec.st.ViewportHeight()
	totalH := 0.0
	if ec.st.Buffer != nil {
		totalH = ec.st.LineTop(ec.st.Buffer.LineCount())
	}
	maxY = math.Max(0, totalH-vh)
	dim = ec.viewportDim()
	return curY, maxY, dim
}

func (ec *elasticController) setOver(v float64) {
	ec.over = v
	ec.overSig.Set(float32(v))
}

func (ec *elasticController) startAnim(now time.Time, x0, v0 float64) {
	ec.animStart = now
	ec.animX0 = x0
	ec.animV0 = v0
	ec.bouncing = true
	ec.setOver(x0)
	if ec.loop != nil {
		ec.loop.Start()
	}
}

func (ec *elasticController) stopAnim() {
	ec.bouncing = false
	ec.animX0 = 0
	ec.animV0 = 0
	if ec.loop != nil {
		ec.loop.Stop()
	}
}

// step evaluates Apple's exact macOS exponential elasticity curve at elapsed time t:
//
//	x(t) = (x0 + elasticAmplitude * v0 * t) * exp(-elasticDecayRate * t)
func (ec *elasticController) step(f ui.Frame) bool {
	if !ec.bouncing {
		return false
	}
	elapsed := f.Now.Sub(ec.animStart)
	if elapsed < 0 {
		elapsed = 0
	}
	t := elapsed.Seconds()
	x := (ec.animX0 + elasticAmplitude*ec.animV0*t) * math.Exp(-elasticDecayRate*t)
	if elapsed >= elasticMinAnimTime && math.Abs(x) < elasticSettlePos {
		ec.bouncing = false
		ec.animX0, ec.animV0 = 0, 0
		ec.setOver(0)
		return false
	}
	ec.setOver(x)
	return true
}

func (ec *elasticController) scrollToY(y float64) {
	ec.st.SetScrollY(y)
	ec.edEl.Relayout()
}

func (ec *elasticController) applyHorizontal(dx float32) bool {
	if dx == 0 || ec.st.SoftWrap {
		return false
	}
	before := ec.st.ScrollX()
	maxX := ec.st.MaxScrollX()
	next := max(float32(0), min(maxX, before+dx))
	if next == before {
		return false
	}
	ec.st.SetScrollX(next)
	ec.edEl.Relayout()
	return true
}

func (ec *elasticController) onScroll(ev ui.ScrollEvent) bool {
	dx, dy := ev.DX, ev.DY
	if ev.Mods&ui.Shift != 0 && dx == 0 {
		dx, dy = dy, 0
	}
	movedX := ec.applyHorizontal(dx)

	now := ec.nowFn()
	dim := ec.viewportDim()

	switch ev.Phase {
	case ui.ScrollBegan:
		ec.inGesture = true
		ec.wasMomentum = false
		ec.momentumDir = 0
		ec.pendingDead = 0
		if ec.bouncing || ec.over != 0 {
			cur := ec.over
			ec.stopAnim()
			ec.raw = invRubberBand(cur, dim)
			ec.setOver(cur)
		}
		ec.vt.reset()
		if dy == 0 {
			return movedX || ec.over != 0
		}
	case ui.ScrollEnded, ui.ScrollCanceled:
		ec.inGesture = false
		ec.pendingDead = 0
		if ec.over != 0 {
			// Exact WebKit ScrollingEffectsController.mm snap-back:
			// finger release snaps straight back to 0 with v0 = 0 => x0 * exp(-λt).
			if ec.over > 0 {
				ec.momentumDir = 1
			} else {
				ec.momentumDir = -1
			}
			ec.lastMomentumAt = now
			ec.raw = 0
			ec.startAnim(now, ec.over, 0)
			return true
		}
		return movedX
	}

	if dy == 0 {
		return movedX
	}

	dy64 := float64(dy)
	curY, maxY, dim := ec.scrollBounds()

	// 1. Active two-finger trackpad drag: stiff hyperbolic resistance outward,
	// crisp 1:1 direct unwind when pushing back toward content (matching AppKit).
	if ev.Phase == ui.ScrollMoved || ev.Phase == ui.ScrollBegan {
		ec.inGesture = true
		ec.wasMomentum = false
		ec.momentumDir = 0
		if ec.bouncing {
			cur := ec.over
			ec.stopAnim()
			ec.raw = invRubberBand(cur, dim)
			ec.setOver(cur)
		}
		ec.vt.add(now, -dy64)
		movedY := ec.dragVertical(curY, maxY, dim, dy64)
		return movedX || movedY
	}

	// 2. Trackpad momentum fling after fingers lift.
	if ev.Momentum {
		if ec.momentumDir != 0 && !ec.lastMomentumAt.IsZero() && now.Sub(ec.lastMomentumAt) > 120*time.Millisecond {
			ec.momentumDir = 0
		}
		// Match Chromium/AppKit phase-transition guard: do not mix pre-lift gesture
		// timestamps with the first momentum tick arriving 1-2ms later.
		if !ec.wasMomentum {
			ec.vt.reset()
			ec.pendingDead = 0
			ec.wasMomentum = true
		}
		ec.lastMomentumAt = now

		// Once edge impact launched the exponential bounce, swallow trailing
		// same-direction macOS momentum ticks so they never fight or pin the animation.
		if ec.momentumDir != 0 {
			if (ec.momentumDir > 0 && dy64 < 0) || (ec.momentumDir < 0 && dy64 > 0) {
				return true
			}
			ec.momentumDir = 0
		}

		if ec.bouncing || ec.over != 0 {
			if (ec.over > 0 && dy64 > 0) || (ec.over < 0 && dy64 < 0) {
				targetY := clampF64(curY+dy64, 0, maxY)
				if targetY != curY {
					ec.scrollToY(targetY)
				}
			}
			return true
		}

		targetY := curY + dy64
		if targetY >= 0 && targetY <= maxY {
			ec.vt.add(now, -dy64)
			if targetY != curY {
				ec.scrollToY(targetY)
				return true
			}
			return movedX
		}

		// Momentum hit the top or bottom edge: clamp scrollY and launch Apple's
		// taut exponential bounce x(t) = (x0 + A*v0*t) * exp(-λt).
		var excess float64
		var impactDir int
		if targetY < 0 {
			if curY > 0 {
				ec.scrollToY(0)
			}
			excess = -targetY // > 0
			impactDir = 1
		} else {
			if curY < maxY {
				ec.scrollToY(maxY)
			}
			excess = -(targetY - maxY) // < 0
			impactDir = -1
		}

		ec.vt.add(now, -dy64)
		inVel := ec.vt.velocity(now)
		if (impactDir > 0 && inVel <= 0) || (impactDir < 0 && inVel >= 0) {
			inVel = -dy64 * 60.0
		}
		// Require minimal impact speed/excess so barely-crawling stops sit rock-solid.
		if math.Abs(inVel) < 180 && math.Abs(excess) < elasticDeadzone {
			ec.momentumDir = impactDir
			return true
		}
		v0 := elasticMaxBounceVel * math.Tanh(inVel/elasticMaxBounceVel)
		ec.raw = 0
		ec.momentumDir = impactDir
		ec.startAnim(now, 0, v0)
		return true
	}

	// 3. Discrete mouse wheel or non-phased scroll device.
	ec.wasMomentum = false
	ec.momentumDir = 0
	if ec.over != 0 && ((ec.over > 0 && dy64 > 0) || (ec.over < 0 && dy64 < 0)) {
		targetY := clampF64(curY+dy64, 0, maxY)
		if targetY != curY {
			ec.scrollToY(targetY)
		}
		ec.startAnim(now, ec.over, 0)
		return true
	}

	targetY := curY + dy64
	if targetY >= 0 && targetY <= maxY {
		if targetY != curY {
			ec.scrollToY(targetY)
			return true
		}
		return movedX
	}

	// Crisp, subtle tactile edge detent for notched wheel / non-phased scroll (~7-9px).
	var excess float64
	if targetY < 0 {
		if curY > 0 {
			ec.scrollToY(0)
		}
		excess = -targetY
	} else {
		if curY < maxY {
			ec.scrollToY(maxY)
		}
		excess = -(targetY - maxY)
	}

	atten := 1.0 / (1.0 + math.Abs(ec.over)/18.0)
	gain := 36.0
	capV := 1500.0
	if ev.Precise {
		gain = 46.0
		capV = 1800.0
	}
	v0 := clampF64(excess*gain, -capV, capV) * atten
	ec.raw = 0
	ec.startAnim(now, ec.over, v0)
	return true
}

// dragVertical implements AppKit's asymmetric edge feel:
// - 10 DIP deadzone at rest so stray trackpad touches never wobble the page
// - Stiff hyperbolic resistance when pulling outward past the edge
// - Direct 1:1 unwind when pushing back toward content (zero rubber lag)
func (ec *elasticController) dragVertical(curY, maxY, dim, dy float64) bool {
	maxRaw := dim * 8.0

	if ec.over != 0 {
		opposing := (ec.over > 0 && dy > 0) || (ec.over < 0 && dy < 0)
		if opposing {
			// AppKit ScrollingEffectsController: opposing delta unwinds stretch 1:1 directly.
			nextOver := ec.over - dy
			if (ec.over > 0 && nextOver <= 0) || (ec.over < 0 && nextOver >= 0) {
				spillDY := -nextOver
				ec.raw = 0
				ec.pendingDead = 0
				ec.setOver(0)
				return ec.applyContentOrEdge(curY, maxY, dim, maxRaw, spillDY)
			}
			ec.setOver(nextOver)
			ec.raw = invRubberBand(nextOver, dim)
			return true
		}
		// Pulling further past edge: accumulate stiff hyperbolic force.
		ec.raw = clampF64(ec.raw-dy, -maxRaw, maxRaw)
		ec.setOver(rubberBand(ec.raw, dim))
		return true
	}

	return ec.applyContentOrEdge(curY, maxY, dim, maxRaw, dy)
}

func (ec *elasticController) applyContentOrEdge(curY, maxY, dim, maxRaw, dy float64) bool {
	targetY := curY + dy
	if targetY < 0 {
		if curY > 0 {
			ec.scrollToY(0)
		}
		return ec.pushEdge(dim, maxRaw, -targetY) // > 0
	}
	if targetY > maxY {
		if curY < maxY {
			ec.scrollToY(maxY)
		}
		return ec.pushEdge(dim, maxRaw, -(targetY - maxY)) // < 0
	}
	ec.pendingDead = 0
	if targetY != curY {
		ec.scrollToY(targetY)
		return true
	}
	return false
}

// pushEdge enforces WebKit's 10 DIP minimum delta threshold before stretching begins.
func (ec *elasticController) pushEdge(dim, maxRaw, force float64) bool {
	if (ec.pendingDead > 0 && force < 0) || (ec.pendingDead < 0 && force > 0) {
		ec.pendingDead = 0
	}
	total := ec.pendingDead + force
	if math.Abs(total) < elasticDeadzone {
		ec.pendingDead = total
		return true
	}
	// Subtract deadzone threshold smoothly so stretch starts continuously from 0.
	if total > 0 {
		total -= elasticDeadzone
	} else {
		total += elasticDeadzone
	}
	ec.pendingDead = 0
	ec.raw = clampF64(total, -maxRaw, maxRaw)
	ec.setOver(rubberBand(ec.raw, dim))
	return true
}

// elasticEditorView mounts editor.View with native macOS NSScrollView / CotEditor-grade
// stiff rubber-band overscroll and exponential snap-back driven by GPU LivePose at 60/120Hz.
func (a *App) elasticEditorView(st *editor.State, focus bool) {
	c := ui.Current()
	ec := newElasticController(st, c)

	ui.Box().
		Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Height(s.Fill),
			s.Overflow(s.Clip),
			s.Background(s.Palette.Background),
		).
		Draw(func(p *ui.Painter, r ui.Rect) {
			// Keep the quiet 1px gutter hairline unbroken through the top/bottom
			// breathing gap while the editor canvas bounces elastically.
			if ec.overSig.Get() == 0 {
				return
			}
			if gw := st.GutterWidth(); gw > 0 {
				th := a.Theme.Get()
				p.Fill(ui.Rect{X: r.X + gw - 1, Y: r.Y, W: 1, H: r.H}, th.Editor.GutterBorder, 0)
			}
		}).
		Children(func() {
			edEl := editor.View(st)
			ec.edEl = edEl
			edEl.OnScroll(ec.onScroll).
				Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					ui.LivePose(func() s.Transform {
						return s.Transform{Y: ec.overSig.Get()}
					}),
				)
			if focus {
				edEl.Focus()
			}
		})
}
