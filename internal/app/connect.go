package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

type connectState struct {
	user                         string
	client                       *spotify.Connect
	mu                           sync.RWMutex
	cluster                      spotify.ConnectCluster
	previousCovers               [3]spotify.Track // observed provider history, presentation only
	previousCoversBlocked        bool             // local ownership changed before its confirmed cluster
	machine                      spotify.ConnectMachine
	ref                          *spotify.ConnectRef
	observer, receiver, applying bool
	// lost tells that Spotify turned down the state this device reported and
	// gave no other: it plays on here, on its own, until Spotify gives one.
	lost       bool
	err        string
	open       bool
	known      map[string]spotify.Track // what Decorate named, by URI
	decorating bool
	castUnsub  func()
	timer      *time.Timer
	jobs       chan func() error
	done       chan struct{}
	stopOnce   sync.Once
	// The volume asked of a device, sent once the request before it is
	// done: a drag turns it a percent at a time, which one by one would
	// walk the device there long after the drag.
	volMu     sync.Mutex
	volTarget string
	volume    float64
	volQueued bool
	// volLocal is when the listener last turned the volume here: Spotify
	// sends what it was told back, a step behind.
	volLocal time.Time
	// handoff is the URI of the song playing here given Spotify again, to
	// play on (upnext): the state that comes back seeks to where it was
	// then, which it has played on from meanwhile.
	handoff string
	// localCollection is explicit context from a current self-cluster
	// snapshot, not the last remote player that happened to play the song.
	localCollection        string
	localCollectionHeld    bool
	clusterCollection      string
	clusterCollectionKnown bool
	sourceChanging         bool
	sourceRequestURI       string
	sourceGeneration       uint64
	transportGeneration    uint64
	collectionSwitchURI    string
	collectionTarget       connectCollectionTarget
	jewelVisual            jewelVisualHold
	jewelRearEpoch         uint64
	jewelRearIntent        jewelRearIntent
	// options are shuffle and repeat as Spotify last said; shuffle and
	// repeat what the listener set since, which it may not say yet.
	options spotify.ConnectOptions
	shuffle held[bool]
	repeat  held[player.RepeatMode]
}

func (s *connectState) isRemoteActive() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	active := s.cluster.Active
	s.mu.RUnlock()
	var clientID string
	if s.client != nil {
		clientID = s.client.ID
	}
	return active != "" && active != clientID
}

// held is a setting changed here, shown as changed while what Spotify says
// is from before it took the change: until, having taken it, it says the
// same, or a while after it took it, or it would not take it. Pressed
// twice, a button can ask for what Spotify said before: that is not
// Spotify having taken it, nor is its answer to the first press, which
// comes after. Nor, as it may take the presses out of order, is its saying
// the same before it took the latest, if it said otherwise since.
type held[T comparable] struct {
	value T
	on    bool
	ask   int       // counts the changes
	until time.Time // zero while Spotify is asked
	said  bool      // the latest Spotify said, since the change, is value
}

// heldFor is how long after Spotify took a change it is held at most.
const heldFor = 10 * time.Second

// set holds v, which Spotify is asked for, and returns which change it is.
func (h *held[T]) set(v T) int {
	h.ask++
	h.value, h.on, h.until, h.said = v, true, time.Time{}, false
	return h.ask
}

// answered takes Spotify's answer to change ask, if it is the latest: it
// took it, or would not, which lets go of it.
func (h *held[T]) answered(ask int, took bool) {
	switch {
	case ask != h.ask:
	case took:
		h.until = time.Now().Add(heldFor)
	default:
		h.on = false
	}
}

// show returns what to show of the setting, got as Spotify said it last,
// if known: fresh if Spotify says it now. The value held shows until
// Spotify, having taken it, last said the same, or the hold is over.
func (h *held[T]) show(got T, known, fresh bool) (T, bool) {
	if h.on && fresh {
		h.said = got == h.value
	}
	if h.on && !h.until.IsZero() && (h.said || known && time.Now().After(h.until)) {
		h.on = false
	}
	if h.on {
		return h.value, true
	}
	return got, known
}

// connectOptions shows shuffle and repeat as Spotify says, o: but those the
// listener just set as they set them. What Spotify said meanwhile, from
// before, undid the button pressed, as much as a few seconds. Empty, it
// shows again what Spotify said last.
func (a *app) connectOptions(o spotify.ConnectOptions) {
	state := a.connect
	shuffleSaid := o.Shuffle != nil
	if shuffleSaid {
		state.options.Shuffle = o.Shuffle
	}
	_, repeatSaid := player.RepeatOf(o)
	if repeatSaid {
		state.options.RepeatContext, state.options.RepeatTrack = o.RepeatContext, o.RepeatTrack
	}
	o = state.options
	if v, ok := state.shuffle.show(o.Shuffle != nil && *o.Shuffle, o.Shuffle != nil, shuffleSaid); ok {
		o.Shuffle = &v
	}
	mode, known := player.RepeatOf(o)
	if mode, ok := state.repeat.show(mode, known, repeatSaid); ok {
		all, one := mode == player.RepeatAll, mode == player.RepeatOne
		o.RepeatContext, o.RepeatTrack = &all, &one
	}
	a.pl.ConnectOptions(o)
}

// connectCommand is (*spotify.Connect).Command; tests swap it.
var connectCommand = (*spotify.Connect).Command

// connectReport is (*spotify.Connect).Report; tests swap it.
var connectReport = (*spotify.Connect).Report

// connectTransfer is (*spotify.Connect).Transfer; tests swap it.
var connectTransfer = (*spotify.Connect).Transfer

// connectPost is (*app).post; tests swap it.
var connectPost = (*app).post

var (
	castWakeTimeout  = 7 * time.Second
	castPollInterval = 250 * time.Millisecond
	castStateMu      sync.Mutex
)

func (a *app) speakersRegistry() *spotify.SpeakerRegistry {
	castStateMu.Lock()
	defer castStateMu.Unlock()
	if a.castRegistry == nil {
		a.castRegistry = spotify.NewSpeakerRegistry()
	}
	return a.castRegistry
}

func (a *app) castWakeupClient() *spotify.CastWakeupClient {
	castStateMu.Lock()
	defer castStateMu.Unlock()
	if a.castWakeup == nil {
		a.castWakeup = spotify.NewCastWakeupClient()
	}
	return a.castWakeup
}

func (a *app) closeCastResources() {
	castStateMu.Lock()
	reg := a.castRegistry
	wu := a.castWakeup
	a.castWakeup = nil
	castStateMu.Unlock()
	if reg != nil {
		reg.Stop()
	}
	if wu != nil {
		wu.Close()
	}
}

func (a *app) connectToCastSpeaker(ctx context.Context, spk *spotify.CastSpeaker) (string, error) {
	var (
		spotifyDevID string
		err          error
	)
	if a.castConnect != nil {
		spotifyDevID, err = a.castConnect(ctx, spk)
	} else {
		spotifyDevID, err = a.castWakeupClient().ConnectSpeaker(ctx, spk)
	}
	if err == nil && spotifyDevID != "" && spk != nil {
		a.speakersRegistry().SetSpotifyDeviceID(spk.ID, spotifyDevID)
	}
	return spotifyDevID, err
}

func connectDoneContext(done <-chan struct{}) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	if done == nil {
		return ctx, cancel
	}
	go func() {
		select {
		case <-done:
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx, cancel
}

func (a *app) stopConnect() {
	state := a.connect
	if state == nil {
		return
	}
	state.stopOnce.Do(func() {
		if state.castUnsub != nil {
			state.castUnsub()
			state.castUnsub = nil
		}
		if state.timer != nil {
			state.timer.Stop()
			state.timer = nil
		}
		if state.done != nil {
			close(state.done)
		}
		if state.client != nil {
			go state.client.Close()
		}
		if a.pl != nil {
			a.pl.Control = nil
		}
		if a.isRemote() {
			if a.pl != nil {
				a.pl.StopConnect()
			}
			state.mu.Lock()
			state.cluster.Active = ""
			state.mu.Unlock()
			a.restoreLocalVolume()
		}
		a.closeCastResources()
		if a.connect == state {
			a.connect = nil
		}
	})
}

func (a *app) startConnect() {
	if a.connect != nil && a.profile != nil && a.connect.user == a.profile.UserID {
		return
	}
	a.stopConnect()
	if a.profile == nil || shotHook != nil || a.quitting {
		return
	}
	hostname, _ := os.Hostname()
	sum := sha256.Sum256([]byte("Vinyl/" + a.profile.UserID + "/" + hostname))
	state := &connectState{user: a.profile.UserID, jobs: make(chan func() error, 32), done: make(chan struct{})}
	state.client = spotify.NewConnect(hex.EncodeToString(sum[:20]), appName+" · "+hostname, func(event spotify.ConnectEvent) {
		a.post(func() {
			if a.connect == state {
				a.connectEvent(event)
			}
		})
	})
	state.client.SetInitialVolume(int(min(max(a.volume, 0), 1) * 65535))
	a.connect = state
	a.pl.Control = a.connectControl
	go func() {
		for {
			select {
			case <-state.done:
				return
			case job := <-state.jobs:
				select {
				case <-state.done:
					return
				default:
				}
				if err := job(); err != nil {
					log.Printf("connect: %v", err)
					a.post(func() {
						if a.connect == state {
							state.err = connectMessage(err)
							a.toast = state.err
						}
					})
				}
			}
		}
	}()
	state.client.Start()
	state.castUnsub = a.speakersRegistry().Subscribe(func() {
		a.post(func() {})
	})
	a.connectTick(state)
}

func (a *app) connectJob(job func() error) bool {
	if a.connect == nil {
		return false
	}
	select {
	case a.connect.jobs <- job:
		return true
	default:
		a.toast = l10n.T("A Connect command is queued. Please try again shortly.")
		return false
	}
}

// connectVolume is (*spotify.Connect).Volume; tests swap it.
var connectVolume = (*spotify.Connect).Volume

// sendVolume asks target for volume v, or has the request already waiting
// ask for it instead.
func (a *app) sendVolume(state *connectState, target string, v float64) {
	state.volMu.Lock()
	queued := state.volQueued
	state.volTarget, state.volume, state.volQueued = target, v, true
	state.volMu.Unlock()
	if queued {
		return
	}
	sent := a.connectJob(func() error {
		state.volMu.Lock()
		target, v := state.volTarget, state.volume
		state.volQueued = false
		state.volMu.Unlock()
		return connectVolume(state.client, target, v)
	})
	if !sent {
		state.volMu.Lock()
		state.volQueued = false
		state.volMu.Unlock()
	}
}

// here does to the player what fn does, as playing here, not through
// Connect.
func (a *app) here(fn func()) {
	control := a.pl.Control
	a.pl.Control = nil
	defer func() { a.pl.Control = control }()
	fn()
}

func (a *app) connectTick(state *connectState) {
	state.timer = time.AfterFunc(5*time.Second, func() {
		a.post(func() {
			if a.connect != state || a.quitting {
				return
			}
			a.reportConnect()
			a.connectTick(state)
		})
	})
}

// connectSpeed is how fast what plays here moves, for Connect: 0 paused.
func (a *app) connectSpeed() float64 {
	if !a.pl.Playing() {
		return 0
	}
	return a.pl.Rate()
}

func (a *app) reportConnect() {
	state := a.connect
	if state == nil || state.applying || !state.receiver || state.ref == nil || a.pl.IsRemote() || a.pl.Loading() {
		return
	}
	index := state.ref.Index
	if index < 0 || index >= len(state.machine.States) {
		return
	}
	paused := !a.pl.Playing()
	state.ref.Paused = paused
	sent := state.machine.States[index].ID
	ref := map[string]any{"state_machine_id": state.machine.ID, "state_id": sent, "paused": paused}
	pos, duration := a.pl.Position().Milliseconds(), a.pl.Duration().Milliseconds()
	if duration > 0 {
		// The page's clock runs a little past the end of the song.
		pos = min(pos, duration)
	}
	speed := a.connectSpeed()
	a.connectJob(func() error {
		// Nothing the listener did: what goes wrong goes to the log, not to a
		// toast that would come back every five seconds.
		err := connectReport(state.client, ref, pos, duration, speed)
		if err != nil {
			log.Printf("connect: %v (state %s, %d of %d ms)", err, sent, pos, duration)
		}
		var turned *spotify.ConnectError
		if errors.As(err, &turned) && turned.Status == http.StatusBadRequest {
			a.post(func() { a.connectTurnedDown(state, sent) })
		}
		return nil
	})
}

// connectTurnedDown takes Spotify's refusal of the state sent, which it would
// refuse each time after: unless a newer state has come since, this device
// stops reporting, and its controls act here, as Spotify turns those down too.
func (a *app) connectTurnedDown(state *connectState, sent string) {
	if a.connect != state || state.ref == nil || state.machine.States[state.ref.Index].ID != sent {
		return
	}
	log.Printf("connect: state %s refused, playing on here", sent)
	a.playingFrom = a.observedCollectionURI()
	state.ref, state.lost = nil, true
	state.jewelVisual = jewelVisualHold{}
	state.clearJewelRear()
	state.localCollection, state.localCollectionHeld = "", false
	state.collectionTarget = connectCollectionTarget{}
}

func (a *app) connectEvent(event spotify.ConnectEvent) {
	state := a.connect
	if event.Err != nil {
		state.err = event.Err.Error()
		log.Printf("connect: %s: %v", event.Kind, event.Err)
	}
	switch event.Kind {
	// Ready is logged too: without it, a log with no Connect in it could
	// not tell one that never started from one that never failed.
	case "observer_ready":
		log.Printf("connect: observer ready")
		state.observer = true
		state.err = ""
	case "receiver_ready":
		log.Printf("connect: ready, as %q", state.client.Name)
		state.receiver = true
		state.lost = false
		state.err = ""
	case "observer_offline":
		state.observer = false
	case "receiver_offline":
		state.receiver = false
		// Not Spotify taking the music away, as a replace_state with no ref
		// is: the dealer dropped, as a link or a proxy drops it now and then.
		// Stopped then, the song went silent where it was with nothing in
		// the log (at 3:54 of one, 2026-11-10). It plays on here, as one
		// whose state Spotify turned down does; the cluster, once back, says
		// if another device took it meanwhile.
		if !a.pl.IsRemote() && state.ref != nil {
			a.playingFrom = a.observedCollectionURI()
		}
		state.ref = nil
		state.localCollection, state.localCollectionHeld = "", false
		state.collectionTarget = connectCollectionTarget{}
	case "cluster":
		cluster, err := spotify.ParseConnectCluster(event.Data)
		if err != nil {
			return
		}
		state.mu.Lock()
		if cluster.Timestamp > 0 && cluster.Timestamp < state.cluster.Timestamp {
			state.mu.Unlock()
			return
		}
		oldActive, oldTimestamp := state.cluster.Active, state.cluster.Timestamp
		oldCluster := state.cluster
		oldSource := state.clusterCollectionURI()
		explicitSource := state.sourceChanging || state.previousCoversBlocked || state.collectionSwitchURI != ""
		source := observedClusterCollection(oldCluster, oldSource, cluster, explicitSource)
		targetObserved := state.collectionTarget.observeTargetCluster(cluster, explicitSource)
		if targetObserved {
			source = state.collectionTarget.scope
		}
		if state.collectionSwitchURI != "" {
			// A delayed snapshot of the requested source can still describe a
			// different playing occurrence. It cannot release the queue fence.
			cur, observed := a.pl.Current(), cluster.Track()
			matching := cur != nil && sameJewelTrack(cur, &observed) && jewelUIDCompatible(cur, &observed)
			if oldActive != cluster.Active || source == state.collectionSwitchURI && matching {
				state.collectionSwitchURI = ""
			}
		}
		// History uses the confirmed scope, not the track's incidental album
		// during a metadata gap. Keep the actual provider payload untouched.
		historyBefore, historyAfter := oldCluster, cluster
		historyBefore.Player.ContextURI, historyAfter.Player.ContextURI = oldSource, source
		// The confirmed request/adjacent UID identifies this occurrence
		// even when its own UID was omitted. Supply that evidence solely
		// to the read-only history observer; neither provider payload nor
		// playable queue gets a fabricated UID.
		if targetObserved && historyAfter.Player.Track.UID == "" {
			historyAfter.Player.Track.UID = state.collectionTarget.track.UID
		}
		if oldSource == state.collectionTarget.scope && historyBefore.Player.Track.UID == "" &&
			state.collectionTarget.matchesCluster(oldCluster) {
			historyBefore.Player.Track.UID = state.collectionTarget.track.UID
		}
		if state.previousCoversBlocked {
			state.previousCovers = cluster.PreviousThree()
			state.previousCoversBlocked = false
		} else {
			state.previousCovers = observeConnectPrevious(historyBefore, historyAfter, state.previousCovers)
		}
		state.cluster = cluster
		state.clusterCollection, state.clusterCollectionKnown = source, true
		if oldActive != cluster.Active || (state.sourceChanging && cluster.Active != state.client.ID && source == state.sourceRequestURI && source != oldSource) {
			state.jewelVisual = jewelVisualHold{}
			if cluster.Active != "" && oldActive != "" || cluster.Active != "" && cluster.Active != state.client.ID || cluster.Active == "" && oldActive != state.client.ID {
				state.clearJewelRear()
			}
			state.sourceChanging = false
			state.sourceGeneration++
			state.transportGeneration++
			state.collectionTarget = connectCollectionTarget{}
		}
		state.mu.Unlock()
		if cluster.Active != "" && cluster.Active != oldActive {
			state.err = ""
		}
		// Playing here, shuffle and repeat are those of the state Spotify
		// gave this device: the cluster's are what it reported, a step
		// behind, and set the buttons back after the state had moved on.
		if cluster.Active != state.client.ID || state.ref == nil {
			options := cluster.Player.Options
			if (cluster.Active == "" || cluster.Active == state.client.ID) && state.ref == nil && a.pl.Current() != nil && !a.pl.IsRemote() {
				// Until Spotify gives this queue a state, its shuffle is local.
				options.Shuffle, state.options.Shuffle = nil, nil
			}
			a.connectOptions(options)
		}
		if cluster.Active != "" && cluster.Active != state.client.ID {
			state.localCollection, state.localCollectionHeld = "", false
			state.collectionSwitchURI = ""
			a.playingFrom = ""
			if oldActive == state.client.ID || oldActive == "" {
				a.localVolume = a.volume
			}
			if dev, ok := cluster.Devices[cluster.Active]; ok {
				remoteVol := float64(min(max(int(dev.Volume), 0), 65535)) / 65535
				if cluster.Active != oldActive || time.Since(state.volLocal) > 2*time.Second {
					a.volume = remoteVol
					if cluster.Active != oldActive {
						state.volLocal = time.Time{}
					}
				}
			}
			state.ref, state.lost = nil, false
			track := cluster.Track()
			if track.ID != "" {
				position := int64(cluster.Player.Position)
				if cluster.Player.Playing && !cluster.Player.Paused && cluster.Timestamp > cluster.Player.Timestamp && cluster.Player.Timestamp > 0 {
					position += int64(cluster.Timestamp - cluster.Player.Timestamp)
				}
				state.applying = true
				a.pl.MirrorConnect(track, time.Duration(max(0, position))*time.Millisecond, cluster.Player.Playing && !cluster.Player.Paused)
				state.applying = false
				a.showConnectQueue(cluster.Queue())
			} else {
				a.pl.StopConnect()
			}
		} else if cluster.Active == state.client.ID || cluster.Active == "" {
			wasRemote := a.isRemote() || (oldActive != "" && oldActive != state.client.ID)
			if a.pl.IsRemote() {
				a.pl.StopConnect()
			}
			if wasRemote {
				a.restoreLocalVolume()
			}
			if cluster.Active == state.client.ID && state.ref != nil {
				if cur := a.pl.Current(); cur != nil && cur.URI() == cluster.Player.Track.URI &&
					(cluster.Timestamp == 0 || cluster.Timestamp > oldTimestamp) {
					state.localCollection = source
					state.localCollectionHeld = jewelPlaylistContext(source) &&
						connectCollectionFallback(collectionURI(state.machine.Attributes.ContextURI), *cur) &&
						!state.sourceChanging && state.collectionSwitchURI == "" && (a.queuedFrom == nil || a.queuedFrom.from.ID() == source)
				}
				// An exact target cluster can arrive before the machine. The
				// old local output is still playing its old occurrence: retain
				// its actual last queue until the matching machine arrives.
				if !targetObserved || state.collectionTarget.machineAck {
					a.connectQueue(state.ref.Index)
				}
				if cluster.Player.Playing && !cluster.Player.Paused {
					a.notePlayedFrom()
				}
			} else {
				state.localCollection, state.localCollectionHeld = "", false
			}
		}
	case "report":
		if state.ref == nil {
			return
		}
		var response struct {
			Machine spotify.ConnectMachine `json:"state_machine"`
			Updated *spotify.ConnectRef    `json:"updated_state_ref"`
		}
		if json.Unmarshal(event.Data, &response) != nil || response.Machine.ID == "" {
			return
		}
		currentID := state.machine.States[state.ref.Index].ID
		for index, next := range response.Machine.States {
			if response.Updated != nil && response.Updated.Index == index || response.Updated == nil && next.ID == currentID {
				track, err := response.Machine.Track(index)
				if next := next.Transitions.Advance; err == nil && next != nil && a.pl.Current() != nil && track.URI() != a.pl.Current().URI() {
					// The answer to a report from before the song ended: the
					// song now is the one after. Dropped, this device went on
					// reporting states Spotify had replaced, each turned down.
					index = next.Index
					track, err = response.Machine.Track(index)
				}
				if err == nil && a.pl.Current() != nil && track.URI() == a.pl.Current().URI() {
					a.noteCollectionMachineAck(response.Machine, &spotify.ConnectRef{Index: index})
					held, keep := a.connectMachineCollection(response.Machine, &spotify.ConnectRef{Index: index})
					if keep {
						state.localCollection, state.localCollectionHeld = held, true
					} else {
						// No occurrence or machine continuity: do not inherit an
						// unproved empty report or a new context.
						state.localCollectionHeld = false
						if uri := collectionURI(response.Machine.Attributes.ContextURI); uri != state.localCollection {
							state.localCollection = ""
						}
					}
					state.machine = response.Machine
					state.ref.Index = index
					// Do not consume a later jump on an older current-track report.
					if !state.collectionTarget.clusterAck || state.collectionTarget.machineAck {
						a.connectQueue(index)
					}
				}
				break
			}
		}
	case "command":
		var command spotify.ConnectCommand
		if json.Unmarshal(event.Data, &command) != nil {
			return
		}
		switch command.Type {
		case "replace_state":
			if command.Ref == nil {
				state.jewelVisual = jewelVisualHold{}
				state.clearJewelRear()
				state.ref = nil
				state.localCollection, state.localCollectionHeld = "", false
				state.collectionTarget = connectCollectionTarget{}
				if !a.pl.IsRemote() {
					a.playingFrom = ""
					a.pl.StopConnect()
				}
				a.connectJob(func() error { return state.client.Report(nil, 0, 0, 0) })
				return
			}
			if len(command.Previous) > 0 && string(command.Previous) != "null" && state.ref != nil {
				var previous struct {
					Machine string `json:"state_machine_id"`
					State   string `json:"state_id"`
					Paused  bool   `json:"paused"`
				}
				if json.Unmarshal(command.Previous, &previous) == nil && (previous.Machine != state.machine.ID || previous.State != state.machine.States[state.ref.Index].ID || previous.Paused != state.ref.Paused) {
					state.err = l10n.T("Connect state conflict. Syncing again…")
					current := map[string]any{"state_machine_id": state.machine.ID, "state_id": state.machine.States[state.ref.Index].ID, "paused": state.ref.Paused}
					position, duration, speed := a.pl.Position().Milliseconds(), a.pl.Duration().Milliseconds(), a.connectSpeed()
					a.connectJob(func() error {
						return state.client.Reject(command.Machine, command.Ref, current, position, duration, speed)
					})
					return
				}
			}
			a.noteCollectionMachineAck(command.Machine, command.Ref)
			held, keep := a.connectMachineCollection(command.Machine, command.Ref)
			wasExplicit := state.sourceChanging
			if !keep {
				state.localCollection, state.localCollectionHeld = "", false
			} else {
				state.localCollection, state.localCollectionHeld = held, true
			}
			if wasExplicit {
				state.collectionSwitchURI = collectionURI(command.Machine.Attributes.ContextURI)
				// For an explicit playlist selection, a machine may report the
				// selected recording's album (or no context) until its real
				// cluster arrives. Fencing against that incidental album locks
				// out the matching requested playlist and its complete queue.
				// This is an awaiting-confirmation fence, not a proof of source.
				if track, err := command.Machine.Track(command.Ref.Index); err == nil &&
					jewelPlaylistContext(state.sourceRequestURI) && connectCollectionFallback(state.collectionSwitchURI, track) {
					state.collectionSwitchURI = state.sourceRequestURI
				}
				state.mu.Lock()
				state.previousCovers = [3]spotify.Track{}
				state.previousCoversBlocked = true
				state.mu.Unlock()
			}
			state.sourceChanging = false
			state.sourceGeneration++
			state.machine = command.Machine
			a.applyConnect(command.Ref, command.Seek)
			// The old cluster or its partial successor can still be in
			// flight. Keep bounded, exact request evidence until the
			// actual target changes, a new source is selected or it expires.
		case "set_volume":
			if command.Volume != nil && !a.isRemote() && time.Since(state.volLocal) > 2*time.Second {
				state.applying = true
				v := float64(min(max(*command.Volume, 0), 65535)) / 65535
				a.volume = v
				a.syncLocalVolume(v)
				a.pl.SetVolume(v)
				state.applying = false
			}
		case "log_out":
			state.jewelVisual = jewelVisualHold{}
			state.clearJewelRear()
			state.ref = nil
			state.localCollection, state.localCollectionHeld = "", false
			state.collectionTarget = connectCollectionTarget{}
			a.playingFrom = ""
			a.pl.StopConnect()
		case "ping":
			a.reportConnect()
		}
	}
}

func (a *app) applyConnect(ref *spotify.ConnectRef, seek *int64) {
	state := a.connect
	track, err := state.machine.Track(ref.Index)
	if err != nil {
		state.err = err.Error()
		a.toast = state.err
		state.ref = nil
		a.pl.StopConnect()
		return
	}
	state.err = ""
	copyRef := *ref
	state.ref, state.lost = &copyRef, false
	wasRemote := a.isRemote()
	state.mu.Lock()
	if state.cluster.Active != state.client.ID {
		state.previousCovers = [3]spotify.Track{}
		state.previousCoversBlocked = true
	}
	state.cluster.Active = state.client.ID
	state.mu.Unlock()
	position := time.Duration(-1)
	if seek != nil {
		position = time.Duration(max(0, *seek)) * time.Millisecond
	}
	if state.handoff == track.URI() {
		position = -1
	}
	state.handoff = ""
	state.applying = true
	a.connectOptions(state.machine.Attributes.Options)
	a.pl.ApplyConnect(track, position, ref.Paused)
	a.connectQueue(ref.Index)
	// A newly acknowledged collection can start with the song already
	// playing. Player.ApplyConnect then reuses that audio without emitting
	// Changed, so reconcile collection history even without a track change.
	if !ref.Paused {
		a.notePlayedFrom()
	}
	state.applying = false
	if wasRemote {
		a.restoreLocalVolume()
	}
	a.reportConnect()
}

// connectQueue shows what follows the machine's state index as Spotify's
// apps do, from the cluster: the machine holds only the track and the one
// after. Until the cluster has come to the track, the machine's two.
func (a *app) connectQueue(index int) {
	state := a.connect
	track, err := state.machine.Track(index)
	if err != nil {
		return
	}
	state.mu.RLock()
	cluster, scope, blocked := state.cluster, state.clusterCollectionURI(), state.previousCoversBlocked
	state.mu.RUnlock()
	queue := cluster.Queue()
	// A genuine source change must not reuse an old playlist's suffix simply
	// because both collections happen to contain the same recording.
	if blocked || state.collectionSwitchURI != "" && scope != state.collectionSwitchURI ||
		state.sourceChanging && state.sourceRequestURI != scope {
		a.pl.ConnectQueue(state.machine.Queue(index))
		return
	}
	expected := state.collectionTarget
	// The requested occurrence is authoritative if it was actually observed
	// within the same active collection. Never select the first duplicate
	// URI encountered merely because the machine omitted its UID.
	exact := expected.scope == scope && expected.valid(cluster.Active) && expected.machineAck &&
		(expected.uniqueURI || expected.clusterAck || previousOccurrence(expected.before, expected.track)) &&
		sameJewelTrack(&track, &expected.track)
	if exact && len(queue) > 0 {
		prev := cluster.PreviousThree()[0]
		// Backward handoff: the prior and the old current were observed in
		// sequence. Reuse this exact suffix only if the new machine itself
		// confirms that its next state returns to that old current.
		if previousOccurrence(prev, expected.track) {
			if next := state.machine.States[index].Transitions.Advance; next != nil {
				if after, err := state.machine.Track(next.Index); err == nil && sameJewelTrack(&after, &queue[0]) {
					queue = append([]spotify.Track{prev}, queue...)
				}
			}
		}
	}
	matches := 0
	for i := range queue {
		if sameJewelTrack(&queue[i], &track) {
			matches++
		}
	}
	for i := range queue {
		if sameJewelTrack(&queue[i], &track) && ((exact && (previousOccurrence(queue[i], expected.track) || i == 0 && expected.matchesCluster(cluster))) ||
			!exact && (i == 0 || matches == 1)) {
			track.UID = queue[i].UID
			track = mergeConnectMetadata(track, queue[i])
			queue[i] = track
			a.showConnectQueue(queue[i:])
			return
		}
	}
	a.pl.ConnectQueue(state.machine.Queue(index))
}

// A partial provider row can be named but omit its actual art. Only
// fill missing fields from the same already-observed recording, preserving
// the incoming occurrence UID, order and playback flags.
func mergeConnectMetadata(t, known spotify.Track) spotify.Track {
	if !sameJewelTrack(&t, &known) {
		return t
	}
	if t.Name == "" {
		t.Name = known.Name
	}
	if len(t.Artists) == 0 || t.Artists[0].Name == "" {
		if len(known.Artists) != 0 {
			t.Artists = known.Artists
		}
	}
	if t.Album.ID == "" || known.Album.ID == "" || t.Album.ID == known.Album.ID {
		if t.Album.ID == "" {
			t.Album.ID = known.Album.ID
		}
		if t.Album.Name == "" {
			t.Album.Name = known.Album.Name
		}
		if t.Album.PicURL == "" {
			t.Album.PicURL = known.Album.PicURL
		}
	}
	if t.Duration == 0 {
		t.Duration = known.Duration
	}
	return t
}

// showConnectQueue shows queue, naming the tracks the cluster gives only
// the URIs of: from what Spotify said before, or once it says.
func (a *app) showConnectQueue(queue []spotify.Track) {
	state := a.connect
	missing := false
	if state.known == nil || len(state.known) > 2000 {
		state.known = map[string]spotify.Track{}
	}
	for i, t := range queue {
		known, seen := state.known[t.URI()]
		if seen {
			t = mergeConnectMetadata(t, known)
		}
		queue[i] = t
		if !t.Unnamed() && t.Album.PicURL != "" && len(state.known) < 2000 {
			// Cache public recording fields, never occurrence identity.
			t.UID = ""
			state.known[t.URI()] = t
		} else if t.Unnamed() && !seen {
			missing = true
		}
	}
	a.pl.ConnectQueue(queue)
	if !missing || state.decorating {
		return
	}
	state.decorating = true
	go func() {
		named, err := spotify.Decorate(queue)
		a.post(func() {
			if a.connect != state {
				return
			}
			state.decorating = false
			if err != nil {
				log.Printf("connect: queue: %v", err)
				return
			}
			if state.known == nil || len(state.known) > 2000 {
				state.known = map[string]spotify.Track{}
			}
			// Those Spotify does not name either are kept as they are, not
			// asked of again.
			for i, t := range queue {
				if t.Unnamed() {
					state.known[t.URI()] = named[i]
				}
			}
			if state.ref != nil || a.pl.IsRemote() {
				a.showConnectQueue(append([]spotify.Track(nil), a.pl.Queue()...))
			}
		})
	}()
}

func (a *app) confirmGapless(current, next spotify.Track) bool {
	state := a.connect
	if state == nil || state.lost {
		return true
	}
	if state.ref == nil || !state.observer || !state.receiver || state.ref.Paused {
		return false
	}
	index := state.ref.Index
	playing, err := state.machine.Track(index)
	if err != nil || playing.URI() != current.URI() {
		return false
	}
	advance := state.machine.States[index].Transitions.Advance
	if advance == nil {
		return false
	}
	track, err := state.machine.Track(advance.Index)
	return err == nil && track.URI() == next.URI()
}

func (a *app) connectControl(action string, value any) bool {
	state := a.connect
	if state == nil || state.applying || state.lost {
		return false
	}
	if !state.observer || !state.receiver {
		if a.pl.IsRemote() || state.ref != nil {
			a.toast = l10n.T("Connect is reconnecting. Please wait.")
			return true
		}
		return false
	}
	state.mu.RLock()
	target := state.cluster.Active
	state.mu.RUnlock()
	if target == "" {
		target = state.client.ID
	}
	extra := map[string]any{}
	if action == "toggle" && target == state.client.ID && state.ref == nil && a.pl.Current() != nil {
		extra = a.connectQueueBody(state, target, player.QueueRequest{Tracks: append([]spotify.Track(nil), a.pl.Queue()...), Start: 0, ContextURI: collectionURI(a.activeCollectionURI())})
		order, at := a.pl.PlayOrder()
		if at >= 0 && at < len(order) {
			extra["options"].(map[string]any)["skip_to"] = map[string]any{"track_index": order[at]}
		}
		extra["options"].(map[string]any)["seek_to"] = a.pl.Position().Milliseconds()
		extra["options"].(map[string]any)["initially_paused"] = a.pl.Playing()
		a.connectJob(func() error { return connectCommand(state.client, target, "play", extra) })
		return true
	}
	switch action {
	case "play":
		state.jewelVisual = jewelVisualHold{}
		state.clearJewelRear()
		state.sourceChanging = true
		state.sourceGeneration++
		state.sourceRequestURI = collectionURI(value.(player.QueueRequest).ContextURI)
		state.collectionTarget = connectCollectionTarget{}
		extra = a.connectQueueBody(state, target, value.(player.QueueRequest))
	case "toggle":
		if a.pl.Playing() {
			action = "pause"
		} else {
			action = "resume"
		}
	case "seek":
		if state.ref != nil && state.machine.States[state.ref.Index].NoSeek {
			a.toast = l10n.T("Seeking is not supported for this content")
			return true
		}
		if target == state.client.ID && !a.pl.IsRemote() {
			// Playing here: it jumps at once and Spotify hears where it
			// is after, rather than being asked to say so, a trip through
			// its servers that took seconds behind a proxy.
			a.here(func() { a.pl.Seek(value.(time.Duration)) })
			a.reportConnect()
			return true
		}
		action = "seek_to"
		extra["value"] = max(0, value.(time.Duration).Milliseconds())
	case "advance":
		if state.ref == nil {
			return false
		}
		next := state.machine.States[state.ref.Index].Transitions.Advance
		if uri, overlapping := value.(string); overlapping {
			// Keep playing to the end if Connect can't advance to the prepared song.
			if next == nil {
				return true
			}
			track, err := state.machine.Track(next.Index)
			if err != nil || track.URI() != uri {
				return true
			}
		}
		if next == nil {
			a.pl.StopConnect()
			return true
		}
		zero := int64(0)
		a.applyConnect(next, &zero)
		return true
	case "shuffle", "repeat":
		// Shown at once, as Spotify is asked.
		answered := func(took bool) {}
		if action == "shuffle" {
			v := value.(bool)
			ask := state.shuffle.set(v)
			answered = func(took bool) { state.shuffle.answered(ask, took) }
			action, extra["value"] = "set_shuffling_context", v
		} else {
			mode := value.(player.RepeatMode)
			ask := state.repeat.set(mode)
			answered = func(took bool) { state.repeat.answered(ask, took) }
			action = "set_options"
			extra["repeating_context"] = mode == player.RepeatAll
			extra["repeating_track"] = mode == player.RepeatOne
		}
		a.connectOptions(spotify.ConnectOptions{})
		sent := a.connectJob(func() error {
			err := connectCommand(state.client, target, action, extra)
			a.post(func() {
				if a.connect == state {
					answered(err == nil)
					a.connectOptions(spotify.ConnectOptions{})
				}
			})
			return err
		})
		if !sent {
			answered(false)
			a.connectOptions(spotify.ConnectOptions{})
		}
		return true
	case "volume":
		volume := value.(float64)
		if target == state.client.ID && !a.isRemote() {
			// Playing here: heard at once, not when Spotify sends it back.
			a.here(func() { a.pl.SetVolume(volume) })
			state.volLocal = time.Now()
			a.volume = volume
			a.syncLocalVolume(volume)
		} else {
			state.volLocal = time.Now()
		}
		a.sendVolume(state, target, volume)
		return true
	case "jump":
		// A track of the queue Spotify gave is skipped to where it is, as
		// Spotify's apps do, rather than played as a queue of its own.
		queue, i := a.pl.Queue(), value.(int)
		if state.ref == nil && !a.pl.IsRemote() {
			return false
		}
		if i < 0 || i >= len(queue) || queue[i].UID == "" {
			// Provider snapshots can be partial. Falling through to Play
			// would replace the full playlist with this visible suffix.
			a.toast = l10n.T("Connect is reconnecting. Please wait.")
			return true
		}
		track := map[string]string{"uri": queue[i].URI(), "uid": queue[i].UID}
		a.rememberCollectionTransport("jump", i)
		generation := state.transportGeneration
		if !a.connectJob(func() error {
			// A failed jump must leave the provider's context and queue
			// intact. Never fall back to playing its truncated snapshot.
			err := connectCommand(state.client, target, "skip_next", map[string]any{"track": track})
			if err != nil {
				a.post(func() {
					if a.connect == state && state.transportGeneration == generation {
						state.collectionTarget = connectCollectionTarget{}
					}
				})
			}
			return err
		}) {
			state.collectionTarget = connectCollectionTarget{}
		}
		return true
	case "queue":
		// Played through Connect, Spotify holds the queue and says what
		// plays next: a song only put in Vinyl's was dropped at its next
		// word. It is put in Spotify's, as phones queue one.
		if state.ref == nil && !a.pl.IsRemote() {
			return false
		}
		action = "add_to_queue"
		track := value.(spotify.Track)
		extra["track"] = map[string]any{"uri": track.URI(), "metadata": map[string]string{"is_queued": "true"}, "provider": "queue"}
	case "upnext":
		// Played through Connect, what comes next is Spotify's: a radio's
		// songs, or none on leaving it, made the queue here only were put
		// back at its next word. Spotify is given the song playing, on from
		// where it is, with them after.
		if state.ref == nil && !a.pl.IsRemote() || a.pl.Current() == nil {
			return false
		}
		queue := append([]spotify.Track{*a.pl.Current()}, value.([]spotify.Track)...)
		action, extra = "play", connectPlayBody(player.QueueRequest{Tracks: queue})
		state.jewelVisual = jewelVisualHold{}
		state.clearJewelRear()
		state.sourceChanging = true
		state.sourceGeneration++
		state.sourceRequestURI = ""
		state.collectionTarget = connectCollectionTarget{}
		options := extra["options"].(map[string]any)
		options["seek_to"] = a.pl.Position().Milliseconds()
		options["initially_paused"] = !a.pl.Playing()
		if !a.pl.IsRemote() {
			state.handoff = queue[0].URI()
		}
	case "reorder":
		// Played through Connect, the queue is Spotify's: moved here, it
		// would be put back at its next word. Spotify is given the queue as
		// it should be, and says so to everyone.
		if state.ref == nil && !a.pl.IsRemote() {
			return false
		}
		state.mu.RLock()
		cluster := state.cluster
		state.mu.RUnlock()
		order, at := a.pl.PlayOrder()
		body := reorderedQueue(cluster, a.pl.Queue(), order, at, value.(player.QueueMove))
		if body == nil {
			a.toast = l10n.T("This queue can't be reordered")
			return true
		}
		action, extra = "set_queue", body
	case "skip_next", "skip_prev":
	default:
		return false
	}
	a.rememberCollectionTransport(action, -1)
	sourceGeneration, transportGeneration := state.sourceGeneration, state.transportGeneration
	if !a.connectJob(func() error {
		err := connectCommand(state.client, target, action, extra)
		if err != nil {
			a.post(func() {
				if a.connect == state {
					if action == "play" && state.sourceGeneration == sourceGeneration {
						state.sourceChanging = false
					}
					if state.transportGeneration == transportGeneration {
						state.collectionTarget = connectCollectionTarget{}
					}
				}
			})
		}
		return err
	}) {
		if action == "play" {
			state.sourceChanging = false
		}
		state.collectionTarget = connectCollectionTarget{}
	}
	return true
}

// connectMessage is err as the listener reads it: a request Spotify turned
// down says only so, what Spotify said of why going to the log.
func connectMessage(err error) string {
	var turned *spotify.ConnectError
	if errors.As(err, &turned) {
		return fmt.Sprintf(l10n.T("Spotify rejected this action (%d). Details are in the log."), turned.Status)
	}
	return err.Error()
}

// reorderedQueue is the body of the command that gives Spotify the queue
// with the move made (set_queue): what is to come, in the new order, and
// what played, as the cluster has them, each track as Spotify gave it. It
// is nil when the queue shown is not the cluster's, as the places of the
// move would not be its places.
func reorderedQueue(cluster spotify.ConnectCluster, queue []spotify.Track, order []int, at int, move player.QueueMove) map[string]any {
	// The places in Next of the songs the queue shows (ConnectCluster.Queue):
	// not its hidden repeats, nor the delimiters between them, which stay
	// where they are.
	var shown []int
	for k, next := range cluster.Player.Next {
		if next.Metadata["hidden"] != "true" && next.URI != "" && !strings.HasPrefix(next.URI, "spotify:delimiter") {
			shown = append(shown, k)
		}
	}
	if at != 0 || len(order) != len(shown)+1 {
		return nil
	}
	for k := 1; k < len(order); k++ {
		if queue[order[k]].URI() != cluster.Player.Next[shown[k-1]].URI {
			return nil
		}
	}
	places := make([]int, len(order))
	for k := range places {
		places[k] = k
	}
	moved := player.MovedOrder(places, at, move.From, move.To)
	if moved == nil {
		return nil
	}
	next := slices.Clone(cluster.Player.Next)
	// As the web player does, a song of the context moved in among the
	// listener's queued songs at the head of what is to come is queued
	// itself: provider queue and is_queued, its uid and metadata kept. A
	// queued song moved down among the context's stays queued.
	var landed []int
	head := true
	for j, k := range moved[1:] {
		tr := cluster.Player.Next[shown[k-1]]
		switch {
		case slices.Contains(move.From, k):
			if tr.Provider == "context" && head {
				landed = append(landed, shown[j])
			}
		case tr.Provider == "queue" && head:
			for _, l := range landed {
				q := next[l]
				q.Provider, q.Metadata = "queue", maps.Clone(q.Metadata)
				if q.Metadata == nil {
					q.Metadata = map[string]string{}
				}
				q.Metadata["is_queued"] = "true"
				next[l] = q
			}
			landed = nil
		default:
			head = false
		}
		next[shown[j]] = tr
	}
	prev := cluster.Player.Prev
	if prev == nil {
		prev = []spotify.ConnectTrack{}
	}
	id := make([]byte, 16)
	rand.Read(id)
	return map[string]any{
		"next_tracks":    next,
		"prev_tracks":    prev,
		"queue_revision": cluster.Player.QueueRevision,
		"logging_params": map[string]any{"command_id": hex.EncodeToString(id)},
	}
}

func (a *app) connectQueueBody(state *connectState, target string, request player.QueueRequest) map[string]any {
	body := connectPlayBody(request)
	if target == state.client.ID && state.ref == nil {
		body["options"].(map[string]any)["player_options_override"] = map[string]any{"shuffling_context": a.pl.Shuffle()}
	}
	return body
}

func connectPlayBody(request player.QueueRequest) map[string]any {
	tracks := make([]map[string]string, 0, len(request.Tracks))
	for _, track := range request.Tracks {
		tracks = append(tracks, map[string]string{"uri": track.URI()})
	}
	return map[string]any{"context": map[string]any{"uri": request.ContextURI, "url": "", "metadata": map[string]any{}, "pages": []any{map[string]any{"tracks": tracks}}}, "play_origin": map[string]any{}, "options": map[string]any{"license": "on-demand", "skip_to": map[string]any{"track_index": request.Start}}}
}

func isPlayableClusterDevice(id, clientID string, dev spotify.ConnectDevice) bool {
	if id == clientID {
		return false
	}
	if dev.Capabilities.Hidden || (dev.Capabilities.CanPlay != nil && !*dev.Capabilities.CanPlay) {
		return false
	}
	return true
}

func matchCastClusterDevice(devices map[string]spotify.ConnectDevice, spotifyDevID, clientID, spkName string, playableOnly bool) string {
	eligible := func(id string, dev spotify.ConnectDevice) bool {
		if playableOnly {
			return isPlayableClusterDevice(id, clientID, dev)
		}
		return id != clientID
	}
	if spotifyDevID != "" {
		if dev, ok := devices[spotifyDevID]; ok && eligible(spotifyDevID, dev) {
			return spotifyDevID
		}
	}
	matchedID := ""
	for id, dev := range devices {
		if !eligible(id, dev) {
			continue
		}
		if strings.EqualFold(dev.Name, spkName) && (matchedID == "" || id < matchedID) {
			matchedID = id
		}
	}
	return matchedID
}

func (s *connectState) matchCastDevice(spotifyDevID, clientID, spkName string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return matchCastClusterDevice(s.cluster.Devices, spotifyDevID, clientID, spkName, false)
}

func (a *app) transferToDevice(state *connectState, targetID string) error {
	if err := connectTransfer(state.client, targetID); err != nil {
		return err
	}
	connectPost(a, func() {
		if a.connect == state {
			state.err = ""
		}
	})
	return nil
}

func (a *app) wakeAndTransferCast(state *connectState, spk *spotify.CastSpeaker) error {
	if state == nil || spk == nil {
		return nil
	}
	select {
	case <-state.done:
		return nil
	default:
	}
	var clientID string
	if state.client != nil {
		clientID = state.client.ID
	}
	connectPost(a, func() {
		if a.connect == state {
			state.err = fmt.Sprintf(l10n.T("Waking %s…"), spk.Name)
		}
	})
	ctx, cancel := connectDoneContext(state.done)
	defer cancel()
	spotifyDevID, err := a.connectToCastSpeaker(ctx, spk)
	if err != nil {
		select {
		case <-state.done:
			return nil
		default:
		}
		return fmt.Errorf(l10n.T("Could not wake %s: %w"), spk.Name, err)
	}

	targetID := state.matchCastDevice(spotifyDevID, clientID, spk.Name)
	if targetID == "" {
		deadline := time.NewTimer(castWakeTimeout)
		defer deadline.Stop()
		ticker := time.NewTicker(castPollInterval)
		defer ticker.Stop()
	wait:
		for {
			select {
			case <-state.done:
				return nil
			case <-deadline.C:
				break wait
			case <-ticker.C:
				if id := state.matchCastDevice(spotifyDevID, clientID, spk.Name); id != "" {
					targetID = id
					break wait
				}
			}
		}
	}

	select {
	case <-state.done:
		return nil
	default:
	}
	if targetID == "" {
		return fmt.Errorf(l10n.T("Woke %s, but timed out waiting for Spotify to connect"), spk.Name)
	}

	return a.transferToDevice(state, targetID)
}
