package app

import (
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

const coverCarouselMode = "cover-carousel"

var iconCoverCarousel = strokeIcon(`<rect x="7" y="5" width="10" height="14" rx="1.5"/><path d="M5 7H2v10h3m14-10h3v10h-3"/>`)

// Cover positions, hit bounds, and z-order change together. Keep the
// proven 380ms curve, but ask for semantic builds at the existing target
// instead of forcing a full app rebuild on every 180/240Hz refresh.
var carouselSlide = ui.Animation{Duration: 380 * time.Millisecond, Ease: ui.CubicBezier(.25, .02, .22, 1), PacedFPS: activePaintFPS}

// The carousel gives the wide listening view to the actual playback order.
// Lyrics switches to the centered lyric reader; List keeps the native queue.
func (a *app) coverCarouselActive(w, h float32) bool {
	return a.lyricsVisualizerMode() == coverCarouselMode && w >= 720 && h >= 500 &&
		(a.npPane == paneCarousel || a.npPane == paneLyrics) && a.pl.Current() != nil && !a.pl.Current().Episode &&
		!(a.pl.ShowsVideo() && a.mvPage() != nil)
}

// A provider can publish a fresh, current-first projection on every skip.
// Keep world coordinates for the seven *painted* occurrences, independently
// of their current actionable queue indexes. Never feed these back to playback.
type carouselOccurrence struct {
	id, uid string
	episode bool
}

func carouselOccurrenceOf(t *spotify.Track) carouselOccurrence {
	return carouselOccurrence{t.ID, t.UID, t.Episode}
}

type carouselSeen struct {
	occurrence carouselOccurrence
	world      int
	epoch      uint64
	source     string
	bmp        *ui.Bitmap // only bounded renditions; the original always belongs to the active slot
}

// Allocated once while the carousel is open, released together on exit.
// Other visualizers don't clear a seven-card cache on every build.
type carouselPaintMemory struct {
	epoch                       uint64
	seen                        [7]carouselSeen
	largeCurrent, largePrevious carouselSeen
}
type carouselMotionState struct {
	basis          int // add to the projection coordinate to get the motion channel's coordinate
	memory         *carouselPaintMemory
	visual         *carouselVisualMemory
	visualReadOnly bool
	visualClock    time.Time
	tier           int
	scope, device  string
	current        carouselOccurrence
	provider       bool
	bed            *ui.Bitmap

	first      *spotify.Track
	orderFirst *int
	version    uint64
	at         int
	anchor     int
	direction  ui.Direction
	width      float32
	center     float32

	// The stage owns the press, so recycling the seven visible cards during
	// a long swipe cannot lose the grab or change the pointer's coordinate space.
	pressed, dragging bool
	startX, startY    float32
	dragLastX         float32
	dragCenter        float32
	tap               int
	tapOK             bool
	hoverX, hoverY    float32
	hoverKnown        bool
	hoverPos          int
	hoverOK           bool
	samples           [8]carouselPointerSample
	sampleCount       int

	// A precision scroll follows the same drag/settle path; the first OS
	// momentum packet (or a brief idle deadline) commits exactly one target.
	scrollDX, scrollV float32
	scrollAt          time.Time
	scrollDragging    bool
	scrollConsumed    bool

	// Keep the release pose continuous across the queue's actual confirmation.
	release       bool
	releaseFrom   float32
	releaseGoal   int
	releaseSpeed  float32
	releaseAt     time.Time
	settleEnd     time.Time
	releaseTrack  int
	releaseMotion ui.Animation
	settling      bool
}

type carouselPointerSample struct {
	at time.Time
	x  float32
}

func (s *carouselMotionState) samplePointer(at time.Time, x float32) {
	if s.sampleCount > 0 && s.samples[0].at == at {
		s.samples[0].x = x
		return
	}
	copy(s.samples[1:], s.samples[:len(s.samples)-1])
	s.samples[0] = carouselPointerSample{at, x}
	s.sampleCount = min(s.sampleCount+1, len(s.samples))
}

func (s *carouselMotionState) pointerVelocity(at time.Time) float32 {
	if s.sampleCount < 2 {
		return 0
	}
	// The newest direction wins. Old samples on the other side of a
	// quick reversal must not propel the cover away from the latest flick.
	last, first := s.samples[0], s.samples[0]
	var direction float32
	for i := 1; i < s.sampleCount; i++ {
		prev := s.samples[i]
		if at.Sub(prev.at) > 90*time.Millisecond {
			break
		}
		dx := first.x - prev.x
		if carouselAbs(dx) > .35 {
			if direction == 0 {
				if at.Sub(first.at) > 75*time.Millisecond {
					return 0
				}
				last = first
				direction = dx
			} else if dx*direction < 0 {
				break
			}
		}
		first = prev
	}
	dt := float32(last.at.Sub(first.at).Seconds())
	if direction == 0 || dt <= 0 {
		return 0
	}
	return (last.x - first.x) / dt
}

// A gesture may traverse real queue entries up to (but never through) the
// original occurrence again. Seven cards are painted at any one time, not
// a seven-entry limit on how far a gesture can travel.
func carouselSwipeLimit(n int) int { return max(0, n-1) }

func carouselDraggedCenter(anchor int, center float32, count int) float32 {
	limit := float32(carouselSwipeLimit(count))
	return max(float32(anchor)-limit, min(float32(anchor)+limit, center))
}

// Project a release by a short deceleration horizon, then select the nearest
// integer play-order position. Reduced Motion keeps one discrete step and
// suppresses all intermediate geometry.
func carouselSwipeGoal(anchor int, center, speed float32, count int, reduce bool) int {
	offset := center - float32(anchor)
	if reduce {
		if carouselAbs(offset) < .27 || count < 2 {
			return anchor
		}
		if offset < 0 {
			return anchor - 1
		}
		return anchor + 1
	}
	speed = max(-15, min(15, speed))
	projected := carouselDraggedCenter(anchor, center+speed*.18, count)
	return int(math.Round(float64(projected)))
}

// A monotonic release curve with the initial slope matched to the flick
// velocity and zero final slope, rather than a hard snap or oscillation.
func carouselSettleAnimation(from float32, goal int, speed float32) ui.Animation {
	dist := float32(goal) - from
	d := carouselAbs(dist)
	ms := max(float32(270), min(float32(540), 280+d*65))
	slope := float32(0)
	if d > .001 && speed*dist > 0 {
		slope = min(3, carouselAbs(speed)*ms/1000/d)
	}
	return ui.Animation{Duration: time.Duration(ms * float32(time.Millisecond)),
		Ease: ui.CubicBezier(.23, slope*.23, .36, 1), PacedFPS: activePaintFPS}
}

// A critically damped paint-only channel keeps velocity on hover reversals.
const carouselHoverMax = 14

var carouselHoverLift = ui.Animation{Spring: ui.SpringOptions{Duration: 310 * time.Millisecond, Precision: .025}}

type carouselPose struct{ x, scale, angle, emphasis float32 }

func carouselAbs(v float32) float32 { return float32(math.Abs(float64(v))) }

// All changing geometry is evaluated from one eased play-order position;
// artwork keeps the same square texture throughout the motion.
func carouselGeometry(offset, side float32) carouselPose {
	dist := carouselAbs(offset)
	direction := float32(1)
	if offset < 0 {
		direction = -1
	}
	near, far := min(1, dist), max(0, dist-1)
	// Match both slopes at the near/far boundary so a cover does not
	// change speed abruptly as it crosses the immediate neighbor.
	nearTravel := near + near*near - near*near*near
	x := direction * side * (.39*dist + .31*nearTravel)
	softNear := smoothWordRamp(near)
	// Ease into the distant planes, too: the old linear tail changed
	// angular and scale velocity abruptly at exactly one card of travel.
	far = far * far / (.22 + far)
	scale := 1 - .18*softNear - .055*min(far, 3)
	return carouselPose{x: x, scale: scale, angle: -direction * (10*softNear + 2*min(far, 2)), emphasis: 1 - softNear}
}

func carouselDimensions(w, h float32) (width, side float32) {
	width = w - 2*min(42, w*.035)
	side = max(120, min(width*.31, h*.47, h-250))
	return
}

// A title is only claimed when it matches the reported collection URI;
// an unrelated playlist that contains the same song is not its origin.
func (a *app) carouselContext(tr *spotify.Track) string {
	return a.carouselContextForScope(tr, a.activeCollectionURI())
}
func (a *app) carouselContextForScope(tr *spotify.Track, id string) string {
	if id == spotify.LikedURI {
		return l10n.T("Liked Songs")
	}
	if id != "" {
		if pending := a.queuedFrom; pending != nil && pending.from.ID() == id && pending.from.List != nil && pending.from.List.DisplayName() != "" {
			return pending.from.List.DisplayName()
		}
		if pl := a.jewelPlaylistMetadata(id); pl != nil && strings.TrimSpace(pl.DisplayName()) != "" {
			return pl.DisplayName()
		}
		if strings.HasPrefix(id, "spotify:album:") {
			if tr.Album.ID == id && tr.Album.Name != "" {
				return tr.Album.Name
			}
			return l10n.T("Album")
		}
		if strings.HasPrefix(id, "spotify:playlist:") {
			return l10n.T("Playlist")
		}
	}
	if name := a.pl.Radio(); name != "" {
		return name
	}
	return l10n.T("Queue")
}

func carouselIndex(q []spotify.Track, order []int, pos int) (int, bool) {
	if pos < 0 || pos >= len(order) {
		return 0, false
	}
	i := order[pos]
	return i, i >= 0 && i < len(q)
}

// Connect's queue is current plus upcoming, not the complete collection.
// A backward gesture must never wrap to the end of that projected suffix.
func (a *app) carouselProviderControlled() bool {
	return a.pl.IsRemote() || a.connect != nil && a.connect.ref != nil && !a.connect.lost
}

// Actual preceding occurrences, nearest first. For provider-owned queues
// only the nearest is actionable through skip_prev; farther covers remain
// visual history, never a request to recreate a queue or blind multi-skip.
func (a *app) carouselProviderPrevious(tr *spotify.Track) [3]spotify.Track {
	state := a.connect
	if tr == nil || state == nil || state.lost || state.client == nil || !a.carouselProviderControlled() {
		return [3]spotify.Track{}
	}
	remote := a.pl.IsRemote()
	state.mu.RLock()
	cluster := state.cluster
	scope := state.clusterCollectionURI()
	previous := state.previousCovers
	blocked := state.previousCoversBlocked
	state.mu.RUnlock()
	if blocked || cluster.Active == "" || remote == (cluster.Active == state.client.ID) ||
		state.collectionSwitchURI != "" && state.collectionSwitchURI != scope ||
		state.user != "" && (a.profile == nil || state.user != a.profile.UserID) {
		return [3]spotify.Track{}
	}
	if tr.UID != "" && cluster.Player.Track.UID != "" && cluster.Player.Track.UID != tr.UID {
		return a.jewelAcknowledgedSkipHistory(tr)
	}
	if cluster.Player.Track.URI != tr.URI() {
		observed := cluster.Track()
		if !sameJewelTrack(tr, &observed) {
			return a.jewelAcknowledgedSkipHistory(tr)
		}
	}
	// Some local fixtures/direct cluster assignments have not gone through
	// an observation event. The server-provided prefix is still authoritative.
	if previous[0].ID == "" {
		previous = cluster.PreviousThree()
	}
	for i, prev := range previous {
		if prev.ID != "" && prev.Album.PicURL == "" {
			previous[i].Album.PicURL = state.known[prev.URI()].Album.PicURL
		}
	}
	return previous
}

const carouselPreviousSlot = -1
const carouselNoRelease = -4

func carouselSlot(q []spotify.Track, order []int, virtual int, provider bool, previous *[3]spotify.Track) (pos, index int, track *spotify.Track, ok bool) {
	if provider {
		if virtual < 0 && virtual >= -3 && previous != nil && previous[-virtual-1].ID != "" {
			return virtual, -1, &previous[-virtual-1], true
		}
		if virtual < 0 || virtual >= len(order) {
			return 0, 0, nil, false
		}
		pos = virtual
	} else {
		if len(order) == 0 {
			return 0, 0, nil, false
		}
		pos = carouselWrap(virtual, len(order))
	}
	index, ok = carouselIndex(q, order, pos)
	if !ok {
		return 0, 0, nil, false
	}
	return pos, index, &q[index], true
}

func carouselProviderBounds(n int, previous *[3]spotify.Track) (int, int) {
	lo := 0
	if previous != nil {
		for _, prev := range previous {
			if prev.ID == "" {
				break
			}
			lo--
		}
	}
	return lo, n - 1
}

func carouselVisibleWindow(center float32, n int, provider bool, previous *[3]spotify.Track) (lo, hi int) {
	if !provider {
		return carouselWindow(center, n)
	}
	lo, hi = carouselProviderBounds(n, previous)
	mid := int(math.Floor(float64(center + .5)))
	return max(lo, mid-3), min(hi, mid+3)
}

// The displayed row is a play-order slot, not a track ID (a playlist can
// contain a song twice). Validate again before submitting to Connect.
func (a *app) carouselChoose(pos, expected int, currentID string, expectedOccurrence ...string) bool {
	order, at := a.pl.PlayOrder()
	q := a.pl.Queue()
	provider := a.carouselProviderControlled()
	if provider && (a.connect == nil || a.connect.lost || a.connect.applying || !a.connect.observer || !a.connect.receiver) {
		a.toast = l10n.T("Connect is reconnecting. Please wait.")
		return false
	}
	if pos == carouselPreviousSlot && expected == -1 && provider && at == 0 {
		cur := a.pl.Current()
		prev := a.carouselProviderPrevious(cur)[0]
		if cur == nil || cur.ID != currentID || prev.ID == "" || !prev.Playable() || len(expectedOccurrence) != 2 || prev.URI() != expectedOccurrence[0] || prev.UID != expectedOccurrence[1] {
			return false
		}
		a.carouselRememberIntent(pos, &prev)
		a.pl.PrevTrack()
		return true
	}
	i, ok := carouselIndex(q, order, pos)
	if !ok || i != expected || pos == at || !q[i].Playable() || a.pl.Current() == nil || a.pl.Current().ID != currentID {
		return false
	}
	if provider && q[i].UID == "" {
		return false
	}
	if len(expectedOccurrence) == 2 && (q[i].URI() != expectedOccurrence[0] || q[i].UID != expectedOccurrence[1]) {
		return false
	}
	if provider {
		a.carouselRememberIntent(pos, &q[i])
	}
	a.pl.Jump(i)
	return true
}

// A visual wrap is not a changed repeat mode or fabricated history.
// It exposes each real queue slot once, and picking it jumps that slot.
func carouselWrap(pos, n int) int {
	return (pos%n + n) % n
}
func carouselDelta(from, to, n int) int {
	delta := to - from
	if delta > n/2 {
		delta -= n
	}
	if delta < -n/2 {
		delta += n
	}
	return delta
}
func carouselWindow(center float32, count int) (lo, hi int) {
	n := min(count, 7)
	mid := int(math.Floor(float64(center + .5)))
	return mid - (n-1)/2, mid + n/2
}

func (a *app) carouselStep(from, step int, currentID string) bool {
	q := a.pl.Queue()
	order, at := a.pl.PlayOrder()
	if at != from || len(order) == 0 || step == 0 {
		return false
	}
	if a.carouselProviderControlled() {
		if step < 0 && at == 0 {
			prev := a.carouselProviderPrevious(a.pl.Current())[0]
			return prev.ID != "" && a.carouselChoose(carouselPreviousSlot, -1, currentID, prev.URI(), prev.UID)
		}
		for pos := from + step; pos >= 0 && pos < len(order); pos += step {
			if i, ok := carouselIndex(q, order, pos); ok && q[i].Playable() {
				return a.carouselChoose(pos, i, currentID, q[i].URI(), q[i].UID)
			}
		}
		return false
	}
	for distance := 1; distance < len(order); distance++ {
		pos := carouselWrap(from+step*distance, len(order))
		i, ok := carouselIndex(q, order, pos)
		if ok && q[i].Playable() {
			return a.carouselChoose(pos, i, currentID)
		}
	}
	return false
}

// Two tiny radius-one passes over 96px preserve faces, silhouettes and
// geometric structures, unlike the heavily blurred ambient palette wash.
// Run once per artwork object on its already-decoded bounded matrix.
func carouselArtBlur(source image.Image) *image.RGBA {
	const n = 96
	small := shrink(source, n)
	px := make([][3]float64, n*n)
	for i := range px {
		px[i] = [3]float64{float64(small.Pix[4*i]), float64(small.Pix[4*i+1]), float64(small.Pix[4*i+2])}
	}
	tmp := make([][3]float64, n*n)
	for range 2 {
		boxBlur(px, tmp, n, 1)
	}
	out := image.NewRGBA(image.Rect(0, 0, n, n))
	for i, p := range px {
		for j := range 3 {
			out.Pix[4*i+j] = uint8(max(0, min(255, p[j])))
		}
		out.Pix[4*i+3] = 255
	}
	return out
}

func (a *app) coverCarouselBackdrop(c *ui.Context, tint ui.Color, art *artwork) {
	base := ui.Hex("#090D13")
	prefs := c.Preferences()
	bed := ui.Box(c.Key("carousel-backdrop")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(base).PassThrough().AccessHidden(true)
	if !prefs.HighContrast && !prefs.ReduceTransparency {
		bed.LinearGradient(ui.LinearGradient{Angle: 148, Stops: []ui.GradientStop{
			{Color: base.Mix(tint, .26), At: 0},
			{Color: base.Mix(tint, .10), At: .46},
			{Color: base, At: 1},
		}})
	}
	if prefs.HighContrast || prefs.ReduceTransparency {
		return
	}
	bmp := materialNeutralBackdrop(art)
	if a.npPane == paneLyrics && bitmap(art) != nil {
		// A 96px cached frosted copy retains much more actual-cover
		// structure than the 48px heavily averaged ambient wash.
		if art.carouselBackdrop == nil {
			if art.matrixSource != nil {
				art.carouselBackdrop = ui.NewBitmap(carouselArtBlur(art.matrixSource))
			} else {
				art.carouselBackdrop = bitmap(art).Frosted()
			}
		}
		bmp = art.carouselBackdrop
	}
	if bmp == nil {
		bmp = backdrop(art)
	}
	if a.npPane == paneCarousel {
		// The wash is decorative and already bounded. Keep its last pixels
		// while the new backdrop loads instead of flashing the flat base.
		if bmp != nil {
			a.coverCarousel.bed = bmp
		} else {
			bmp = a.coverCarousel.bed
		}
	}
	if bmp == nil {
		return
	}
	// The small cached actual-cover bitmap is sampled directly, without
	// compositing a rotated full-window layer or recomputing a blur.
	// Slow motion changes only the source destination, not app layout.
	lyricsView := a.npPane == paneLyrics
	hidden := c.WindowHidden()
	bed.Draw(func(p *ui.Painter, r ui.Rect) {
		alpha := float32(.23)
		phase := a.pl.SongPosition().Seconds() / 9
		dx, dy := float32(0), float32(0)
		if lyricsView {
			alpha = .46
			if !p.Preferences().ReduceMotion {
				dx = float32(math.Sin(phase)) * r.W * .045
				dy = float32(math.Cos(phase*.73)) * r.H * .035
			}
		}
		cover := ui.Rect{X: r.X - r.W*.12 + dx, Y: r.Y - r.H*.12 + dy, W: r.W * 1.24, H: r.H * 1.24}
		if lyricsView {
			bw, bh := bmp.Size()
			cover = coverRect(ui.Rect{X: r.X - r.W*.07 + dx, Y: r.Y - r.H*.07 + dy, W: r.W * 1.14, H: r.H * 1.14}, float32(bw), float32(bh))
		}
		p.ImageRegion(bmp, ui.Rect{}, cover, ui.ImageOptions{Tint: white.Alpha(alpha)})
		if lyricsView && a.pl.Playing() && a.pl.Ready() && !a.pl.Loading() && !hidden && !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(24)
		}
	})

}

func (a *app) coverCarouselContent(c *ui.Context, tr *spotify.Track, art *artwork, tint, accent ui.Color, w, h float32) {
	width, side := carouselDimensions(w, h)
	d := deepGlassColors(tint, c.Preferences())
	d.action = accent.Mix(white, .32)
	if d.high {
		d.action = white
	}

	if a.npPane == paneLyrics {
		a.carouselCenteredLyrics(c, tr, w, h)
		a.deepGlassDock(c.Key("carousel-dock"), tr, tint, d, width)
		return
	}
	o, at := a.pl.PlayOrder()
	q := a.pl.Queue()
	valid := false
	if i, ok := carouselIndex(q, o, at); ok && q[i].ID == tr.ID && q[i].Episode == tr.Episode {
		valid = true
	}

	frame := a.carouselBridgeFrame(c, tr, q, o, at)
	label := a.carouselContext(tr)
	if frame.active() {
		label = frame.snap.label
	}
	ui.Column(c.Key("cover-carousel")).Grow(1).MinHeight(0).Width(width).AlignSelf(ui.Center).Center().Gap(18).
		Role(ui.RoleGroup).Label(l10n.T("Cover Carousel")).Children(func() {
		ui.Row(c.Key("carousel-context")).AlignSelf(ui.Center).AlignItems(ui.Center).Gap(8).
			Padding(7, 13).MaxWidth(width * .85).Children(func() {
			identityIconAt(c, iconCoverCarousel, 22).TextColor(d.action)
			metadataText(c.Key("context-title"), label).FontSize(19).
				FontWeight(700).TextColor(d.ink).SingleLine().MinWidth(0).Shrink(1)
			if frame.active() {
				ui.Box(c).Width(1).Height(15).Background(d.rim).Shrink(0)
				ui.Text(c, l10n.T("Loading…")).FontSize(13).TextColor(d.secondary).Shrink(0)
			} else if valid {
				ui.Box(c).Width(1).Height(15).Background(d.rim).Shrink(0)
				ui.Text(c, fmt.Sprintf("%d / %d", at+1, len(o))).FontSize(13).FontFeatures("tnum").
					Direction(ui.LeftToRight).TextColor(d.secondary).Shrink(0)
			}
		})
		a.coverCarouselStage(c, tr, art, d, width, side, q, o, at, valid, frame)
		ui.Column(c.Key("carousel-now")).AlignSelf(ui.Center).MaxWidth(width * .85).AlignItems(ui.Center).Gap(4).Children(func() {
			title := ui.ButtonBase(c.Key("song-link")).Label(l10n.T("Album") + ": " + tr.Name).MinWidth(0).MaxWidthPercent(100).Cursor(ui.CursorPointer)
			ink := d.ink
			if title.Hovered() {
				ink = d.action
			}
			title.Children(func() {
				metadataText(c.Key("song"), tr.Name).FontSize(min(32, side*.08)).FontWeight(750).TextColor(ink).TextAlign(ui.Center).SingleLine().MinWidth(0).Shrink(1)
			})
			if title.Clicked() {
				a.nowPlaying = false
				if tr.Album.ID != "" {
					a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
				} else {
					a.search(tr.Name)
				}
			}
			if len(tr.Artists) > 0 {
				// The native artists link resolves each real artist ID, or
				// searches its displayed name if provider metadata lacks ID.
				oldNext := a.next
				a.artistLinks(c.Key("artist-links"), tr.Artists, 18, d.secondary, d.ink)
				if a.next != oldNext {
					a.nowPlaying = false
				}
			}
		})
	})
	a.deepGlassDock(c.Key("carousel-dock"), tr, tint, d, width)
}

func (a *app) coverCarouselStage(c *ui.Context, tr *spotify.Track, art *artwork, d deepGlassInk, width, side float32, q []spotify.Track, order []int, at int, valid bool, frame ...carouselVisualFrame) {
	s := &a.coverCarousel
	s.visualClock = c.Now()
	stage := ui.Box(c.Key("carousel-stage")).Size(width, side+30).Clip().FocusGroup(ui.Horizontal).
		AlignSelf(ui.Center)

	dir := float32(1)
	if c.Direction() == ui.RightToLeft {
		dir = -1
	}
	bridge := carouselVisualFrame{}
	if len(frame) > 0 {
		bridge = frame[0]
	} else {
		bridge = a.carouselBridgeFrame(c, tr, q, order, at)
	}
	if bridge.active() {
		a.paintCarouselBridge(c, stage, tr, art, d, width, side, dir, bridge)
		return
	}
	s.visualReadOnly = false
	if !valid {
		*s = carouselMotionState{}
		stage.Children(func() { a.carouselCard(c, tr, bitmap(art), d, width, side, 0, -1, 0, 0, tr.ID, false) })
		return
	}
	provider := a.carouselProviderControlled()
	previous := [3]spotify.Track{}
	if provider && at == 0 {
		previous = a.carouselProviderPrevious(tr)
	}
	count := len(order)
	if provider {
		for _, prev := range previous {
			if prev.ID != "" {
				count++
			}
		}
	}
	bound := func(v float32) float32 {
		if !provider {
			return v
		}
		lo, hi := carouselProviderBounds(len(order), &previous)
		return max(float32(lo), min(float32(hi), v))
	}
	actionBound := func(v float32) float32 {
		if provider {
			v = max(float32(carouselPreviousSlot), v)
		}
		return bound(v)
	}
	resolve := func(virtual int) (int, int, *spotify.Track, bool) {
		return carouselSlot(q, order, virtual, provider, &previous)
	}
	// The stage's input handler captures the press even when its child
	// cards reorder/recycle. Mark it draggable for native touch routing.
	stage.Dragged()
	if s.memory == nil {
		s.memory = new(carouselPaintMemory)
	}
	mem := s.memory
	scope, device := a.activeCollectionURI(), ""
	if provider && a.connect != nil {
		a.connect.mu.RLock()
		device = a.connect.cluster.Active
		a.connect.mu.RUnlock()
	}
	changed := s.first != &q[0] || s.orderFirst != &order[0] || s.version != a.pl.QueueOrderVersion() ||
		s.width != width || s.direction != c.Direction() || s.provider != provider || s.scope != scope || s.device != device
	if changed {
		current := carouselOccurrenceOf(tr)
		world, continuous := mem.worldOf(current)
		if current == s.current && at == s.at && current.id != "" {
			// During a long verified drag the playing cover may have left the
			// seven-slot render window. Its separate confirmed anchor persists.
			world, continuous = s.anchor+s.basis, true
		}
		stableSource := scope == s.scope && device == s.device && s.provider == provider && s.width == width && s.direction == c.Direction()
		sameCurrent := continuous && world == s.anchor+s.basis && at == s.at
		// Connect publishes a replacement slice even on a same-track heartbeat.
		// Keep the grab, pointer samples and projected pose only if its visible
		// occurrence order is still identical. A changed source, actual skip or
		// changed target invalidates the capture instead of using stale indexes.
		sameVisible := stableSource && sameCurrent
		if sameVisible {
			for i := range mem.seen {
				entry := &mem.seen[i]
				if entry.epoch != mem.epoch {
					continue
				}
				_, _, live, ok := resolve(entry.world - s.basis)
				if !ok || entry.occurrence != carouselOccurrenceOf(live) {
					sameVisible = false
					break
				}
			}
		}
		continuous = continuous && stableSource && (scope != "" || sameVisible)
		keepGrab := sameVisible && (s.pressed || s.scrollDragging)
		if keepGrab {
			// The handler built below uses the new authoritative queue; the drag
			// remains at precisely its latest pointer position.
		} else if continuous {
			// Leave the actual animation channel in its original coordinate system:
			// a second provider snapshot mid-glide cannot reset elapsed time or speed.
			shift := world - at - s.basis
			if s.settling && s.releaseTrack != carouselNoRelease && s.releaseGoal == at+shift {
				s.releaseGoal, s.releaseTrack = at, carouselNoRelease
				s.releaseFrom -= float32(shift)
			} else if shift == 0 && s.settling && s.releaseTrack != carouselNoRelease {
				// A provider heartbeat can arrive before it confirms the request.
				// Continue only if that exact occurrence still occupies the target.
				remembered := mem.seen[carouselWrap(s.releaseGoal+s.basis, len(mem.seen))]
				_, _, live, ok := resolve(s.releaseGoal)
				if !ok || remembered.epoch != mem.epoch || remembered.world != s.releaseGoal+s.basis || remembered.occurrence != carouselOccurrenceOf(live) {
					s.release, s.settling = false, false
					s.releaseTrack = carouselNoRelease
				}
			} else if shift != 0 || s.releaseTrack != carouselNoRelease {
				s.release, s.settling = false, false
				s.releaseTrack = carouselNoRelease
			}
			s.basis += shift
			s.center -= float32(shift)
			s.anchor, s.pressed, s.dragging, s.scrollDragging = at, false, false, false
		} else {
			*s = carouselMotionState{anchor: at, center: float32(at), releaseTrack: carouselNoRelease, bed: s.bed, memory: mem, visual: s.visual, visualClock: c.Now()}
			*mem = carouselPaintMemory{}
			stage.Jump("position", float32(at))
		}
		s.scope, s.device, s.provider = scope, device, provider
	} else if at != s.at {
		s.pressed, s.dragging, s.scrollDragging = false, false, false
		if s.releaseTrack == at && s.settling {
			// A long swipe can wrap at either end. Retain the explicitly
			// selected virtual position, not a shortest-path guess.
			s.anchor = s.releaseGoal
			s.releaseTrack = carouselNoRelease
		} else {
			s.settling, s.release = false, false
			delta := at - s.at
			if !provider {
				delta = carouselDelta(s.at, at, len(order))
			}
			s.anchor += delta
			if absCarouselInt(delta) > 3 {
				stage.Jump("position", float32(s.anchor+s.basis))
			}
		}
	}
	// Rebase only at rest; a wrapped queue must not teleport mid-gesture.
	if (absCarouselInt(s.anchor) > len(order)*4+100 || absCarouselInt(s.basis) > 100000) && !s.pressed && !s.scrollDragging && !s.settling && stage.Settled("position") {
		s.anchor, s.basis = at, 0
		stage.Jump("position", float32(at))
	}
	s.first, s.orderFirst, s.version, s.at, s.direction, s.width = &q[0], &order[0], a.pl.QueueOrderVersion(), at, c.Direction(), width
	s.current = carouselOccurrenceOf(tr)
	reduce := c.Preferences().ReduceMotion

	// Resolve against the live queue, preserving the real occurrence ID.
	// An unavailable target is replaced only by the closest playable slot
	// in this bounded gesture; a missing/changed queue never guesses.
	release := func(from, speed float32, now time.Time, cancel bool) {
		s.pressed, s.dragging, s.scrollDragging = false, false, false
		goal := s.anchor
		_, liveAt := a.pl.PlayOrder()
		if !cancel && s.version == a.pl.QueueOrderVersion() && liveAt == s.at {
			want := int(actionBound(float32(carouselSwipeGoal(s.anchor, from, speed, count, reduce))))
			if want != s.anchor {
				step := 1
				if want < s.anchor {
					step = -1
				}
				pos, _, wantedTrack, ok := resolve(want)
				selectable := func(pos int, track *spotify.Track) bool {
					return track.Playable() && (!provider || pos == carouselPreviousSlot || pos >= 0 && track.UID != "")
				}
				// Search back toward the actual current slot before trying
				// a slightly further playable slot in the same gesture.
				if !ok || !selectable(pos, wantedTrack) {
					found := false
					for j := want - step; j != s.anchor; j -= step {
						if pos, _, track, ok := resolve(j); ok && selectable(pos, track) {
							want = j
							found = true
							break
						}
					}
					if !found {
						for j := want + step; absCarouselInt(j-s.anchor) <= carouselSwipeLimit(count) && float32(j) == actionBound(float32(j)); j += step {
							if pos, _, track, ok := resolve(j); ok && selectable(pos, track) {
								want = j
								found = true
								break
							}
						}
					}
					if !found {
						want = s.anchor
					}
				}
				// Set the anticipated release before Jump: locally it can
				// synchronously change the Player's current queue slot.
				if pos, index, track, ok := resolve(want); ok && want != s.anchor && a.carouselChoose(pos, index, tr.ID, track.URI(), track.UID) {
					goal = want
				}
			}
		}
		s.release, s.settling = true, true
		s.releaseFrom, s.releaseGoal, s.releaseSpeed, s.releaseAt = from, goal, speed, now
		s.releaseTrack = carouselNoRelease
		if goal != s.anchor {
			if pos, _, _, ok := resolve(goal); ok {
				s.releaseTrack = pos
			}
		}
		s.releaseMotion = carouselSettleAnimation(from, goal, speed)
	}
	// OS precision-scroll packets do not expose a distinct 'finger up'.
	// Wait for momentum, or a short quiet interval, before the one commit.
	if s.scrollDragging {
		remaining := 150*time.Millisecond - c.Now().Sub(s.scrollAt)
		if remaining <= 0 {
			release(s.dragCenter, s.scrollV, c.Now(), false)
			s.scrollConsumed = true
		} else {
			c.After(remaining)
		}
	}

	goal := float32(s.anchor)
	if s.settling && s.releaseTrack != carouselNoRelease {
		// Isolate unconfirmed remote playback. If the provider doesn't
		// confirm in time return gently to the actual playing track.
		left := 950*time.Millisecond - c.Now().Sub(s.releaseAt)
		if left <= 0 {
			s.releaseTrack = carouselNoRelease
			s.releaseGoal = s.anchor
			s.releaseMotion = carouselSettleAnimation(s.center, s.anchor, 0)
			s.settleEnd = c.Now().Add(s.releaseMotion.Duration)
		} else {
			goal = float32(s.releaseGoal)
			c.After(left)
		}
	}
	if s.release {
		if !reduce {
			stage.Jump("position", s.releaseFrom+float32(s.basis))
		}
		s.release = false
		s.settleEnd = c.Now().Add(s.releaseMotion.Duration)
	}
	if (s.pressed || s.scrollDragging) && !reduce {
		s.center = stage.Jump("position", s.dragCenter+float32(s.basis)) - float32(s.basis)
	} else {
		animation := carouselSlide
		if s.settling {
			animation = s.releaseMotion
		}
		s.center = stage.AnimateTo("position", goal+float32(s.basis), animation) - float32(s.basis)
		// Paint-only hover updates can outlive the last paced position build.
		// Request one exact terminal sample, so even a long flick ends on the
		// true card center and doesn't leave a fractional pixel at idle.
		if s.settling && !s.settleEnd.IsZero() {
			if left := s.settleEnd.Sub(c.Now()); left > 0 && !reduce {
				c.After(left)
			} else {
				s.center = stage.Jump("position", goal+float32(s.basis)) - float32(s.basis)
				s.settleEnd = time.Time{}
			}
		}
		if s.settling && s.releaseTrack == carouselNoRelease && stage.Settled("position") {
			s.settling = false
		}
	}
	center := s.center
	// Hover is a single choice shared by both physical directions, even for
	// disabled visual history. Stage.Hovered requests a frame on exit; the
	// input handler requests builds only when the hovered card actually changes.
	s.hoverOK = false
	if stage.Hovered() && s.hoverKnown && !s.pressed && !s.scrollDragging && !reduce {
		if virtual, ok := carouselHit(center, len(order), width, side, dir, s.hoverX, s.hoverY, provider, &previous); ok {
			if pos, _, _, found := resolve(virtual); found {
				s.hoverPos, s.hoverOK = pos, true
			}
		}
	}
	stage.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 || ev.Mods != 0 {
				return false
			}
			s.pressed, s.dragging = true, false
			s.scrollDragging = false
			s.startX, s.startY = ev.X, ev.Y
			s.dragLastX, s.dragCenter = ev.X, s.center
			s.hoverX, s.hoverY, s.hoverKnown = ev.X, ev.Y, true
			s.sampleCount = 0
			s.samplePointer(ev.Time, ev.X)
			s.tap, s.tapOK = carouselHit(s.center, len(order), width, side, dir, ev.X, ev.Y, provider, &previous)
			s.settling, s.release = false, false
			s.releaseTrack = carouselNoRelease
			return true
		case ui.InputPointerMove, ui.InputPointerUp:
			s.hoverX, s.hoverY, s.hoverKnown = ev.X, ev.Y, true
			if !s.pressed || ev.Button != 0 {
				// Track the painted geometry, not ButtonBase.Hovered (which is
				// false on visible but non-actionable older provider history).
				virtual, ok := carouselHit(s.center, len(order), width, side, dir, ev.X, ev.Y, provider, &previous)
				pos, _, _, found := resolve(virtual)
				ok = ok && found
				return ok != s.hoverOK || ok && pos != s.hoverPos
			}
			dx, dy := ev.X-s.startX, ev.Y-s.startY
			s.samplePointer(ev.Time, ev.X)
			if !s.dragging && carouselAbs(dx) >= 5 && carouselAbs(dx) > carouselAbs(dy) {
				s.dragging = true
			}
			if s.dragging {
				// Integrate pointer deltas, clamped to actual available slots. A
				// reversal at an end immediately travels back instead of having to
				// undo an invisible accumulated overscroll before the cards move.
				s.dragCenter = bound(carouselDraggedCenter(s.anchor, s.dragCenter-(ev.X-s.dragLastX)*dir/(side*.70), count))
				s.dragLastX = ev.X
			}
			if ev.Kind == ui.InputPointerUp {
				if ev.Canceled || !s.dragging {
					if !ev.Canceled && carouselAbs(dx) < 5 && carouselAbs(dy) < 5 && s.tapOK {
						if pos, i, track, ok := resolve(s.tap); ok {
							a.carouselChoose(pos, i, tr.ID, track.URI(), track.UID)
						}
					}
					s.pressed, s.dragging = false, false
				} else {
					v := -s.pointerVelocity(ev.Time) * dir / (side * .70)
					release(s.dragCenter, v, ev.Time, false)
				}
			}
			return true
		case ui.InputScroll:
			if !ev.Precise || ev.Mods != 0 || s.pressed {
				return false
			}
			if ev.Time.Sub(s.scrollAt) > 180*time.Millisecond {
				s.scrollDX, s.scrollV, s.scrollConsumed = 0, 0, false
			}
			if ev.Momentum {
				owned := s.scrollDragging || s.scrollConsumed
				if s.scrollDragging {
					release(s.dragCenter, s.scrollV, ev.Time, false)
					s.scrollConsumed = true
				}
				if owned {
					s.scrollAt = ev.Time
				}
				return owned
			}
			if s.scrollDX == 0 && !s.scrollDragging && !s.scrollConsumed && carouselAbs(ev.DX) <= carouselAbs(ev.DY) {
				return false
			}
			if !s.scrollConsumed {
				if !s.scrollDragging {
					s.dragCenter = s.center
					s.scrollDragging = true
					s.settling, s.release = false, false
					s.releaseTrack = carouselNoRelease
				}
				s.scrollDX += ev.DX
				if dt := float32(ev.Time.Sub(s.scrollAt).Seconds()); dt > 0 && dt < .15 {
					speed := ev.DX * dir / (side * .70) / dt
					s.scrollV = s.scrollV*.35 + speed*.65
				}
				s.dragCenter = bound(carouselDraggedCenter(s.anchor, s.dragCenter+ev.DX*dir/(side*.70), count))
				if reduce && carouselAbs(s.scrollDX) >= side*.19 {
					release(s.dragCenter, 0, ev.Time, false)
					s.scrollConsumed = true
				}
			}
			s.scrollAt = ev.Time
			return true
		}
		return false
	})
	// Seven unique real queue entries, at any position. Request a stable
	// tier for the projected cover height at this DPI, never one new
	// texture per animation frame. A selected cover uses current original art.
	pixels := side * .86 * c.PixelScale()
	tier := 320
	if pixels > 320 {
		tier = 480
	}
	if pixels > 480 {
		tier = 640
	}
	s.tier = tier
	if provider {
		a.carouselRememberVerified(tr, q, order, at, changed)
	}
	mem.epoch++
	cur := carouselOccurrenceOf(tr)
	if mem.largeCurrent.bmp != nil && cur != mem.largeCurrent.occurrence {
		mem.largePrevious, mem.largeCurrent = mem.largeCurrent, carouselSeen{}
	}
	stage.Children(func() {
		usedPrevious := false
		lo, hi := carouselVisibleWindow(center, len(order), provider, &previous)
		for virtual := lo; virtual <= hi; virtual++ {
			pos, i, track, ok := resolve(virtual)
			if !ok {
				continue
			}
			bmp := bitmap(art)
			if pos != at || bmp == nil {
				bmp = bitmap(a.art.getCover(a.carouselPresentationArtURL(track), tier, false))
			}
			bmp, used := mem.remember(virtual+s.basis, track, bmp, pos == at)
			usedPrevious = usedPrevious || used
			a.carouselCard(c, track, bmp, d, width, side, (float32(virtual)-center)*dir, pos, i, at, tr.ID, pos != at, s.hoverOK && s.hoverPos == pos)
		}
		if !usedPrevious {
			mem.largePrevious = carouselSeen{}
		}
	})
}

func (s *carouselPaintMemory) remember(world int, track *spotify.Track, bmp *ui.Bitmap, current bool) (*ui.Bitmap, bool) {
	usedPrevious := false
	slot := &s.seen[carouselWrap(world, len(s.seen))]
	occurrence, source := carouselOccurrenceOf(track), track.Album.PicURL
	// A selected original and the neighbor's thumbnail load independently.
	// Preserve only art for this exact occurrence and compatible source;
	// never show the outgoing cover as the incoming track's artwork.
	inherited := slot.world == world && slot.occurrence == occurrence && (source == "" || source == slot.source)
	if source == "" && inherited {
		source = slot.source
	}
	if bmp == nil {
		if inherited {
			bmp = slot.bmp
		}
		if bmp == nil && s.largeCurrent.occurrence == occurrence && (source == "" || source == s.largeCurrent.source) {
			bmp = s.largeCurrent.bmp
		}
		if bmp == nil && s.largePrevious.occurrence == occurrence && (source == "" || source == s.largePrevious.source) {
			bmp = s.largePrevious.bmp
			usedPrevious = bmp != nil
		}
	}
	memo := carouselSeen{world: world, epoch: s.epoch, occurrence: occurrence, source: source, bmp: bmp}
	if bmp != nil {
		if bw, bh := bmp.Size(); max(bw, bh) > 640 {
			if current {
				s.largeCurrent = memo
			}
			// Retain at most one outgoing original, not seven large textures.
			memo.bmp = nil
			if inherited {
				memo.bmp = slot.bmp
			}
		}
	}
	*slot = memo
	return bmp, usedPrevious
}

// Ambiguous/replaced queues start at rest; a projection handoff only follows
// an occurrence already seen in the last frame, never a guess by track title.
func (s *carouselPaintMemory) worldOf(want carouselOccurrence) (int, bool) {
	if s.epoch == 0 || want.id == "" {
		return 0, false
	}
	world, found := 0, false
	for i := range s.seen {
		v := &s.seen[i]
		if v.epoch == s.epoch && v.occurrence == want {
			if found {
				return 0, false
			}
			world, found = v.world, true
		}
	}
	return world, found
}

// The outside slot changes at +/-3.5. Fade to zero before it changes
// identity, and blend in the small cached frosted cover as it recedes.
func carouselEdgeTreatment(offset float32) (fade, soft float32) {
	d := carouselAbs(offset)
	if d >= 3.5 {
		return 0, 1
	}
	return clamp01(1 - smoothWordRamp((d-2.65)/.85)), smoothWordRamp((d - 1.85) / 1.35)
}

func absCarouselInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Use the card's exact unskewed rectangle and invert its Y shear at
// the center transform origin. Closest visual depth wins if covers overlap.
// This keeps tap selection consistent with the skewed rendered button.
func carouselHit(center float32, n int, width, side, dir, x, y float32, provider bool, previous *[3]spotify.Track) (int, bool) {
	lo, hi := carouselVisibleWindow(center, n, provider, previous)
	best, bestDist, ok := 0, float32(1e9), false
	for virtual := lo; virtual <= hi; virtual++ {
		offset := (float32(virtual) - center) * dir
		pose := carouselGeometry(offset, side)
		cardW, cardH := side*pose.scale*(1-.22*(1-pose.emphasis)), side*pose.scale
		cx, cy := width*.5+pose.x, 15+side*.5
		dx := x - cx
		dy := y - cy - float32(math.Tan(float64(pose.angle)*math.Pi/180))*dx
		dist := carouselAbs(offset)
		if carouselAbs(dx) <= cardW*.5 && carouselAbs(dy) <= cardH*.5 && dist <= bestDist {
			best, bestDist, ok = virtual, dist, true
		}
	}
	return best, ok
}

func (a *app) carouselCard(c *ui.Context, tr *spotify.Track, bmp *ui.Bitmap, d deepGlassInk, width, side, offset float32, pos, index, at int, currentID string, neighbor bool, hovered ...bool) {
	pose := carouselGeometry(offset, side)
	fade, soft := carouselEdgeTreatment(offset)
	if p := c.Preferences(); p.HighContrast || p.ReduceTransparency {
		fade, soft = 1, 0
	}
	edge := d.rim.Mix(d.action, pose.emphasis*.72)
	edge = edge.Alpha(.48 + .52*pose.emphasis)
	// A foreshortened affine plane gives the receding perspective without
	// MyGo's expensive projective rasterization of every full-size subtree.
	// Its final-sized geometry/clip never contains a second masked layer.
	fold := 1 - .22*(1-pose.emphasis)
	cardW, cardH := side*pose.scale*fold, side*pose.scale
	left := (width-cardW)*.5 + pose.x
	card := ui.ButtonBase(c.Key(pos+a.coverCarousel.basis)).Absolute().Top(15+(side-cardH)*.5).Left(left).Size(cardW, cardH).
		Radius(10).
		ZIndex(10000 - int(carouselAbs(offset)*1000)).Label(tr.Name).AccessSelected(pos == at).
		FocusRingColor(d.action).Transform(ui.Skewing(0, pose.angle))
	if !neighbor {
		// The dock artwork match must be available at rest for the
		// Now Playing entrance/exit, but never start a second transition
		// on a moving carousel card (its geometry is already animated).
		s := &a.coverCarousel
		if s.visualReadOnly || s.pressed || s.scrollDragging || s.settling || carouselAbs(s.center-float32(s.anchor)) > .002 {
			card.Bind(&a.npHeroCover)
		} else {
			a.nowPlayingHero(c, tr, card, ui.ElementTransition{})
		}
	}

	if a.coverCarousel.visualReadOnly {
		card.Disabled(true).DimDisabled(false)
	}
	if pos < carouselPreviousSlot {
		// A deeper historical cover has no exact provider jump target.
		card.Disabled(true).DimDisabled(false)
	}
	if neighbor && !tr.Playable() {
		card.Disabled(true).Opacity(.46)
	}
	// The surface moves inside a stationary hit target: a pointer over the
	// lower rim doesn't repeatedly lose/reacquire hover as the cover rises.
	lift := float32(0)
	over := false
	if len(hovered) > 0 {
		over = hovered[0]
	} else {
		over = card.Hovered()
	}
	if over && !c.Preferences().ReduceMotion && !a.coverCarousel.pressed && !a.coverCarousel.scrollDragging {
		lift = -min(float32(carouselHoverMax), side*.05)
	}
	card.Children(func() {
		ui.Box(c.Key("surface")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
			Radius(10).Background(d.reader.Alpha(fade*(1-soft))).Border(1+2*pose.emphasis, edge.Alpha(fade*(1-soft))).
			AnimatePose(ui.Pose{Y: lift}, carouselHoverLift).Children(func() {
			if bmp == nil {
				ui.Box(c.Key("cover")).Absolute().Top(3).Left(3).Right(3).Bottom(3).
					Center().PassThrough().AccessHidden(true).Children(func() { identityIconAt(c, iconNote, 50).TextColor(d.secondary) })
			} else {
				// Crossfade to the immutable frosted edge texture as the
				// plane recedes. No MaskLinearGradient, no moving clip
				// texture, no per-frame pixel generation or GPU upload.
				opacity := fade * (1 - .17*(1-pose.emphasis))
				if opacity*(1-soft) > .003 {
					ui.Image(c.Key("art"), bmp).Absolute().Top(3).Left(3).Right(3).Bottom(3).Fit(ui.FillBox).Radius(8).
						Opacity(opacity * (1 - soft)).PassThrough().AccessHidden(true)
				}
				if opacity*soft > .003 {
					ui.Image(c.Key("edge-soft"), bmp.FrostedEdge(offset < 0)).Absolute().Top(3).Left(3).Right(3).Bottom(3).Fit(ui.FillBox).Radius(8).
						Opacity(opacity * soft).PassThrough().AccessHidden(true)
				}
			}
		})
	})
	// Keyboard/accessibility activation remains native. Pointer selection
	// is handled by the stable stage capture, rather than a recycled card.
	if card.Clicked() && neighbor && !a.coverCarousel.visualReadOnly {
		a.carouselChoose(pos, index, currentID, tr.URI(), tr.UID)
	}
}

// The centered lyric reader follows the same provider timestamps and player
// clock as every other lyrics view. It never advances a line on a timer alone.
func (a *app) carouselCenteredLyrics(c *ui.Context, tr *spotify.Track, w, h float32) {
	lines, loaded := a.pl.Lyrics()
	box := ui.Box(c.Key("carousel-centered-lyrics")).Grow(1).FillWidth().MinHeight(0).Clip()
	box.Children(func() {
		if !loaded || len(lines) == 0 {
			ui.Column(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Center().Children(func() {
				if !loaded {
					stageSkeleton(c, npShimmer(c), 48, w)
				} else {
					ui.Text(c, l10n.T("Lyrics unavailable")).FontSize(28).FontWeight(700).TextColor(white.Alpha(.72))
				}
			})
			return
		}
		if lines[0].Unsynced {
			// A synchronized display must not invent timings. Keep the
			// normal read-through for plain, unsynced text.
			ui.Column(c.Key("carousel-unsynced")).Absolute().Top(0).Bottom(0).Left(0).Right(0).PaddingX(w * .12).
				Children(func() { a.lyricsPane(c, tr, h) })
			return
		}
		pos := a.pl.SongPosition()
		cur := lyrics.Index(lines, pos)
		quiet, until := carouselQuiet(lines, cur, pos, a.pl.Duration())
		if a.pl.Playing() {
			wait := time.Duration(-1)
			if cur+1 < len(lines) {
				wait = lines[cur+1].At - pos
			}
			if quiet && until > pos && (wait < 0 || until-pos < wait) {
				wait = until - pos
			}
			if !quiet && cur >= 0 {
				if cur+1 < len(lines) && lines[cur+1].At-lines[cur].End > 4*time.Second && lines[cur].End+time.Second > pos {
					wait = min(wait, lines[cur].End+time.Second-pos)
				}
				if cur+1 == len(lines) && a.pl.Duration()-lines[cur].End > 4*time.Second && lines[cur].End+time.Second > pos {
					wait = lines[cur].End + time.Second - pos
				}
			}
			if wait >= 0 {
				c.After(max(time.Millisecond, time.Duration(float64(wait)/max(.1, a.pl.Rate()))))
			}
		}
		if quiet {
			ui.Row(c.Key("carousel-rest")).Absolute().Top(0).Bottom(0).Left(0).Right(0).Center().Gap(13).Children(func() {
				for i := range 3 {
					ui.Box(c.Key(i)).Size(12, 12).Radius(6).Background(white.Alpha(.40 + float32(i)*.07))
				}
			})
			return
		}
		l := lines[cur]
		size := min(64, max(27, min(w*.044, h*.085)))
		reduced := c.Preferences().ReduceMotion
		// Shape each line a single time. Paint the actual sung-word
		// envelope/dissolve on the retained glyph geometry at 90Hz.
		// Full view builds are only for line/next-line/translation changes.
		body := ui.Column(c.Key("carousel-line")).Absolute().Top(0).Bottom(0).Left(0).Right(0).
			Padding(12, w*.13, 55, w*.13).Center().Gap(16)
		body.Children(func() {
			width := w * .74
			current := a.carouselLyrics.line(0, tr.ID, &lines[cur], c.Theme().Font, size, width)
			var previous *carouselLyricLine
			if !reduced && cur > 0 && l.At-lines[cur-1].End < 2*time.Second && pos < l.At+450*time.Millisecond {
				previous = a.carouselLyrics.line(1, tr.ID, &lines[cur-1], c.Theme().Font, size, width)
				if a.pl.Playing() {
					c.After(max(time.Millisecond, time.Duration(float64(l.At+450*time.Millisecond-pos)/max(.1, a.pl.Rate()))))
				}
			}
			var change time.Duration
			if cur+1 < len(lines) {
				change = lines[cur+1].At
				if l.End > l.At && change-l.End > 4*time.Second {
					change = l.End + time.Second
				}
			} else if l.End > l.At && a.pl.Duration()-l.End > 4*time.Second {
				change = l.End + time.Second
			}
			focused := a.settings.LyricsStyle == "focused"
			hidden := c.WindowHidden()
			ui.Box(c.Key("current-words")).Width(width).Height(current.height).Role(ui.RoleText).Label(l.Text).
				Draw(func(p *ui.Painter, r ui.Rect) {
					at := a.pl.SongPosition()
					if previous != nil && at >= l.At && at < l.At+450*time.Millisecond {
						previous.paint(p, r, at, l.At, focused, false, true)
					}
					current.paint(p, r, at, change, focused, reduced, false)
					if a.pl.Playing() && a.pl.Ready() && !a.pl.Loading() && !hidden && !reduced {
						moving, next := carouselLyricMoving(&l, at, change, len(current.words))
						if previous != nil && at < l.At+450*time.Millisecond {
							moving = true
						}
						if moving {
							p.AnimationFrameRate(activePaintFPS)
						} else if next > at {
							p.After(max(time.Millisecond, time.Duration(float64(next-at)/max(.1, a.pl.Rate()))))
						}
					}
				})
			if reduced && a.pl.Playing() {
				for _, wd := range l.Words {
					if wd.Start > pos {
						c.After(max(time.Millisecond, time.Duration(float64(wd.Start-pos)/max(.1, a.pl.Rate()))))
						break
					}
					if wd.End > pos {
						c.After(max(time.Millisecond, time.Duration(float64(wd.End-pos)/max(.1, a.pl.Rate()))))
						break
					}
				}
			}
			if l.Translation != "" {
				ui.Text(c.Key("translation"), l.Translation).FillWidth().Direction(lyricDirection(l.Translation)).TextAlign(ui.Center).
					FontSize(size * .43).FontWeight(600).TextColor(white.Alpha(.67))
			}
			// Keep the preview's two-line area stable, even while it dissolves.
			// At promotion, finish the old preview in the same slot while
			// the actual active line enters above and its new preview arrives.
			var upcoming, promoted *carouselLyricLine
			var reveal time.Duration
			previewSize := size * .5
			nextBox := ui.Box(c.Key("next-words")).Width(width).Height(previewSize*2.5 + 24).Clip()
			if cur+1 < len(lines) && !lyrics.IsCredit(lines[cur+1].Text) {
				reveal = max(l.At, lines[cur+1].At-5*time.Second)
				if pos >= reveal {
					upcoming = a.carouselLyrics.line(2, tr.ID, &lines[cur+1], c.Theme().Font, previewSize, width)
					nextBox.Role(ui.RoleText).Label(lines[cur+1].Text)
				} else if a.pl.Playing() {
					c.After(max(time.Millisecond, time.Duration(float64(reveal-pos)/max(.1, a.pl.Rate()))))
				}
			}
			if !reduced && cur > 0 && !lyrics.IsCredit(l.Text) &&
				!carouselWasQuietBefore(lines, cur) && pos < l.At+450*time.Millisecond {
				promoted = a.carouselLyrics.line(3, tr.ID, &lines[cur], c.Theme().Font, previewSize, width)
				if a.pl.Playing() {
					c.After(max(time.Millisecond, time.Duration(float64(l.At+450*time.Millisecond-pos)/max(.1, a.pl.Rate()))))
				}
			}
			nextBox.Draw(func(p *ui.Painter, r ui.Rect) {
				at := a.pl.SongPosition()
				moving := false
				var next time.Duration
				if promoted != nil && at >= l.At && at < l.At+450*time.Millisecond {
					promoted.paintPreview(p, r, at, max(lines[cur-1].At, l.At-5*time.Second), l.At, false)
					moving = true
				}
				if upcoming != nil {
					upcoming.paintPreview(p, r, at, reveal, upcoming.at, reduced)
					if !reduced {
						movingNext, wake := carouselPreviewMoving(at, reveal, upcoming.at)
						moving = moving || movingNext
						next = wake
					}
				}
				if !reduced && !hidden && a.pl.Playing() && a.pl.Ready() && !a.pl.Loading() {
					if moving {
						p.AnimationFrameRate(activePaintFPS)
					} else if next > at {
						p.After(max(time.Millisecond, time.Duration(float64(next-at)/max(.1, a.pl.Rate()))))
					}
				}
			})
		})
	})
}

// Use the same word ramp and sung emphasis as the normal live lyric
// reader, on exactly the provider/parser's existing spans. The active
// word is brighter than both the waiting and already sung words.
func carouselWordOpacity(pos time.Duration, word lyrics.Word, focused, reduced bool) float32 {
	if reduced {
		if pos >= word.Start && pos < word.End {
			return 1
		}
		if pos >= word.End {
			return .68
		}
		return .30
	}
	fade := clamp01(float32((pos - word.Start).Seconds() / max(.05, (word.End-word.Start).Seconds())))
	if focused {
		fade = smoothWordRamp(fade)
	}
	base := float32(.30 + .38*fade)
	return base + (1-base)*carouselWordGlow(pos, word)
}

// The same C2-continuous ramp at both ends, with a gentle release tail;
// no discontinuous max() at the start/end of a provider word.
func carouselWordGlow(pos time.Duration, word lyrics.Word) float32 {
	duration := max(60*time.Millisecond, word.End-word.Start)
	attack := max(45*time.Millisecond, min(150*time.Millisecond, duration/3))
	release := max(100*time.Millisecond, min(240*time.Millisecond, duration/2))
	in := smoothWordRamp(float32(pos-word.Start) / float32(attack))
	out := smoothWordRamp(float32(pos-word.Start-duration) / float32(release))
	sung := smoothWordRamp(float32(pos-word.Start) / float32(duration))
	return in * (.65 + .35*sung) * (1 - out)
}

type carouselLyricCache struct{ lines [4]*carouselLyricLine }
type carouselLyricLine struct {
	track, text, font   string
	at, end             time.Duration
	size, width, height float32
	words               []lyrics.Word
	timed               bool
	layout              *ui.TextLayout
}

func (cache *carouselLyricCache) line(slot int, track string, l *lyrics.Line, font string, size, width float32) *carouselLyricLine {
	if old := cache.lines[slot]; old != nil && old.track == track && old.at == l.At && old.end == l.End && old.text == l.Text && old.font == font && old.size == size && old.width == width && old.timed == (len(l.Words) > 0) && sameCarouselWords(old.words, l.Words) {
		return old
	}
	words := append([]lyrics.Word(nil), l.Words...)
	timed := len(words) > 0
	if !timed {
		// Split plain synchronized lines into visual spans for the same
		// entrance/exit dissolve as timed lyrics. Every active span shares
		// the real line bounds; timed remains false, so no sung-word clock
		// is invented. Preview chunks keep their visual-only timing.
		for _, part := range strings.SplitAfter(l.Text, " ") {
			if part != "" {
				words = append(words, lyrics.Word{Text: part})
			}
		}
		if len(words) == 0 {
			words = append(words, lyrics.Word{Text: l.Text})
		}
		if slot < 2 {
			for i := range words {
				words[i].Start, words[i].End = l.At, l.End
			}
		}
	}
	spans := make([]ui.Span, len(words))
	for i, w := range words {
		spans[i] = ui.Span{Text: w.Text}
	}
	weight := 800
	if slot >= 2 {
		weight = 550
	}
	layout := ui.ShapeRichTextWith(spans, ui.Font{Family: font, Size: size, Weight: weight, LineHeight: 1.25}, ui.TextShape{Width: width, Align: ui.Center, Direction: lyricDirection(l.Text)})
	_, height := layout.Size()
	result := &carouselLyricLine{track: track, text: l.Text, font: font, at: l.At, end: l.End, size: size, width: width, height: height, words: words, timed: timed, layout: layout}
	if slot == 0 {
		cache.lines[1] = cache.lines[0]
	} else if slot == 2 {
		cache.lines[3] = cache.lines[2]
	}
	cache.lines[slot] = result
	return result
}
func sameCarouselWords(a, b []lyrics.Word) bool {
	if len(b) == 0 {
		return true // unsynced/line-timed identity is already checked by the full text and times
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A line enters on its real cue, with the same staggered desktop ease
// and inverse spatial dissolve as its outgoing words. Compress the entrance
// into the existing 450ms handoff so the just-sung words stay responsive.
const (
	carouselLineInTime = 320 * time.Millisecond
	carouselLineInSpan = 130 * time.Millisecond
)

func carouselLineInStep(n int) time.Duration {
	if n <= 1 {
		return 0
	}
	return min(45*time.Millisecond, carouselLineInSpan/time.Duration(n-1))
}

func carouselLineIn(pos, at time.Duration, i, n int) float32 {
	return deskIn(clamp01(float32(pos-at-time.Duration(i)*carouselLineInStep(n)) / float32(carouselLineInTime)))
}

// Desktop dissolve uses retained glyph geometry at the animation cadence.
// A fixed-radius shadow approximates the soft focus at both ends without
// allocating a blurred layer or reshaping the text on every frame.
func (l *carouselLyricLine) paint(p *ui.Painter, r ui.Rect, pos, change time.Duration, focused, reduced, ghost bool) {
	f := deskFade{pos: pos, at: l.at, change: change, n: len(l.words)}
	shift := float32(0)
	if !reduced && change > 0 {
		shift = 5 * deskOut(clamp01(float32(pos-(change-deskOutFrom))/float32(deskOutFrom+450*time.Millisecond)))
	}
	tail := float32(1)
	if ghost {
		tail = 1 - deskOut(clamp01(float32(pos-change)/float32(450*time.Millisecond)))
	}
	y := r.Y + (r.H-l.height)*.5 - shift
	if ghost {
		y -= 18 * (1 - tail)
	}
	p.TextLayoutRepaintScaled(l.layout, r.X, y, white, func(i int) (ui.Color, ui.TextShadow, ui.Point, float32) {
		w := l.words[i]
		color := float32(1)
		glow := float32(0)
		if l.timed {
			color = carouselWordOpacity(pos, w, focused, reduced)
			if !reduced {
				glow = carouselWordGlow(pos, w)
			}
		}
		in, out := float32(1), float32(0)
		if !reduced {
			if !ghost {
				in = carouselLineIn(pos, l.at, i, len(l.words))
			}
			_, out = f.easedWord(i, w.End)
		}
		arriving := 1 - in
		alpha := in * (1 - out) * tail
		shadow := ui.TextShadow{}
		if alpha > 0 && (glow > 0 || arriving > 0 || out > 0 && out < 1) {
			shadow = ui.NewTextShadow(0, 2*arriving-2*out, 7, white.Alpha(alpha*(.48*glow+.20*max(arriving, out))))
		}
		spread := (float32(i)+.5)/float32(max(1, len(l.words))) - .5
		return white.Alpha(color * alpha), shadow, ui.Point{X: spread * 30 * (arriving + out), Y: 18*arriving - 22*out}, 1 + .075*glow*(1-out)*in*tail
	})
}

// The upcoming preview is never marked sung. Its reveal and dissolve are
// tied to the actual next lyric timestamp, and use the desktop stagger.
func carouselPreviewEnvelope(pos, reveal, change time.Duration, i, n int) (enter, out, tail float32) {
	f := deskFade{pos: pos, at: reveal, change: change, n: n, enters: true}
	enter, out = f.easedWord(i, 0)
	tail = 1 - deskOut(clamp01(float32(pos-change)/float32(450*time.Millisecond)))
	return
}
func (l *carouselLyricLine) paintPreview(p *ui.Painter, r ui.Rect, pos, reveal, change time.Duration, reduced bool) {
	y := r.Y + 12
	p.TextLayoutRepaintScaled(l.layout, r.X, y, white, func(i int) (ui.Color, ui.TextShadow, ui.Point, float32) {
		if reduced {
			return white.Alpha(.30), ui.TextShadow{}, ui.Point{}, 1
		}
		enter, out, tail := carouselPreviewEnvelope(pos, reveal, change, i, len(l.words))
		alpha := enter * (1 - out) * tail
		spread := (float32(i)+.5)/float32(max(1, len(l.words))) - .5
		shadow := ui.TextShadow{}
		if alpha > 0 && (enter < 1 || out > 0) {
			shadow = ui.NewTextShadow(0, -2*out, 7, white.Alpha(.12*alpha))
		}
		return white.Alpha(.30 * alpha), shadow, ui.Point{X: spread * 30 * out, Y: 10*(1-enter) - 18*out}, 1
	})
}
func carouselPreviewMoving(pos, reveal, change time.Duration) (bool, time.Duration) {
	if pos >= reveal && pos < reveal+deskInSpan+deskInTime {
		return true, 0
	}
	if pos >= change-deskOutFrom && pos < change+450*time.Millisecond {
		return true, 0
	}
	if reveal > pos {
		return false, reveal
	}
	if change-deskOutFrom > pos {
		return false, change - deskOutFrom
	}
	return false, 0
}
func carouselWasQuietBefore(lines []lyrics.Line, cur int) bool {
	prev := lines[cur-1]
	return prev.End > prev.At && lines[cur].At-prev.End > 4*time.Second
}
func carouselLyricMoving(l *lyrics.Line, pos, change time.Duration, spans int) (bool, time.Duration) {
	var next time.Duration
	add := func(t time.Duration) {
		if t > pos && (next == 0 || t < next) {
			next = t
		}
	}
	// Include the complete staggered entrance in paint-only motion.
	if pos < l.At+carouselLineInTime+time.Duration(max(0, spans-1))*carouselLineInStep(spans) {
		return true, 0
	}
	if change > 0 {
		from := change - deskOutFrom
		if pos >= from && pos < change+450*time.Millisecond {
			return true, 0
		}
		add(from)
	}
	for _, w := range l.Words {
		to := w.Start + max(60*time.Millisecond, w.End-w.Start) + 240*time.Millisecond
		if pos >= w.Start && pos < to {
			return true, 0
		}
		add(w.Start)
	}
	return false, next
}

// Quiet intervals are determined by actual lyric times, including an intro
// and a known outro. No fabricated words or beat-based placeholders.
func carouselQuiet(lines []lyrics.Line, cur int, pos, duration time.Duration) (bool, time.Duration) {
	if cur < 0 {
		return true, lines[0].At
	}
	end := lines[cur].End
	next := duration
	if cur+1 < len(lines) {
		next = lines[cur+1].At
	}
	if end > lines[cur].At && next-end > 4*time.Second && pos >= end+time.Second {
		return true, next
	}
	return false, 0
}
