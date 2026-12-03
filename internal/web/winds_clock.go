package web

import (
	"context"
	"sync"
	"time"
)

// Rellotge d'un torn interactiu de vent.
//
// Abans un torn tenia un sol termini (windTurnTimeout) per a totes les rondes
// i comptava també el temps que la persona trigava a respondre una aprovació.
// Amb un model local lent (Qwen 3.8 Flash Next, ~26 s per crida) una web de
// 32 passos ja va trigar 20,6 minuts: les cinc rondes que el torn pot fer no
// hi cabien. Ara el termini és per ronda (windRoundTimeout), es reinicia a
// cada auto-continuació i no corre mentre s'espera la persona. Un sostre dur
// (windTurnMaxTime) evita que un torn quedi viu per sempre.
//
// Quan el temps de la ronda s'esgota, el context acaba amb
// context.DeadlineExceeded i no amb Canceled: el bucle ho tracta com un
// termini (tanca amb una resposta parcial i «Continua»), no com un «atura»
// de la persona (tornAturat).

// windRoundTimeout és el temps actiu d'una ronda de passos d'un torn de vent.
var windRoundTimeout = 15 * time.Minute

// windTurnMaxTime és el sostre d'un torn sencer, esperes incloses.
var windTurnMaxTime = 2 * time.Hour

// windClockTick és cada quan es mira el rellotge (els tests el redueixen).
var windClockTick = time.Second

type windTurnClock struct {
	mu         sync.Mutex
	limit      time.Duration
	roundStart time.Time
	paused     int
	pausedAt   time.Time
	pausedDur  time.Duration
	expired    bool
}

func (c *windTurnClock) active(now time.Time) time.Duration {
	d := now.Sub(c.roundStart) - c.pausedDur
	if c.paused > 0 {
		d -= now.Sub(c.pausedAt)
	}
	return d
}

func (c *windTurnClock) newRound() {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.roundStart, c.pausedDur = now, 0
	if c.paused > 0 {
		c.pausedAt = now
	}
}

func (c *windTurnClock) pause() func() {
	c.mu.Lock()
	if c.paused == 0 {
		c.pausedAt = time.Now()
	}
	c.paused++
	c.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.paused--; c.paused == 0 {
				c.pausedDur += time.Since(c.pausedAt)
			}
		})
	}
}

// overdue marca el rellotge com a vençut si la ronda ha passat del límit.
func (c *windTurnClock) overdue() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.expired && c.active(time.Now()) > c.limit {
		c.expired = true
	}
	return c.expired
}

func (c *windTurnClock) isExpired() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.expired
}

// windClockCtx és el context del torn: Err torna DeadlineExceeded quan la
// ronda ha vençut. Té el seu propi canal Done perquè els contextos fills no
// s'enganxin directament al cancelCtx de sota (que diria Canceled) i en
// demanin l'error a aquest.
type windClockCtx struct {
	context.Context
	clock *windTurnClock
	done  chan struct{}
}

func (c *windClockCtx) Done() <-chan struct{} { return c.done }

func (c *windClockCtx) Err() error {
	select {
	case <-c.done:
	default:
		return nil
	}
	if c.clock.isExpired() {
		return context.DeadlineExceeded
	}
	return c.Context.Err()
}

func (c *windClockCtx) Value(key any) any {
	if _, ok := key.(windClockKey); ok {
		return c.clock
	}
	return c.Context.Value(key)
}

type windClockKey struct{}

// withWindTurnClock és el context d'un torn interactiu de vent: ronda a
// ronda (windRoundTimeout) i amb un sostre (windTurnMaxTime).
func withWindTurnClock(parent context.Context) (context.Context, context.CancelFunc) {
	return withWindRoundClock(parent, windRoundTimeout)
}

// withWindRoundClock és withWindTurnClock amb un altre temps per ronda (els
// trams de fons d'un encàrrec, winds_encarrec.go).
func withWindRoundClock(parent context.Context, round time.Duration) (context.Context, context.CancelFunc) {
	capped, cancelCap := context.WithTimeout(parent, windTurnMaxTime)
	inner, cancel := context.WithCancel(capped)
	clock := &windTurnClock{limit: round, roundStart: time.Now()}
	ctx := &windClockCtx{Context: inner, clock: clock, done: make(chan struct{})}
	go func() {
		defer recoverGo("winds_clock")
		defer close(ctx.done)
		tick := time.NewTicker(windClockTick)
		defer tick.Stop()
		for {
			select {
			case <-inner.Done():
				return
			case <-tick.C:
				if clock.overdue() {
					cancel()
				}
			}
		}
	}()
	return ctx, func() { cancel(); cancelCap() }
}

// windClockNewRound reinicia el temps de la ronda (auto-continuació).
func windClockNewRound(ctx context.Context) {
	if c, ok := ctx.Value(windClockKey{}).(*windTurnClock); ok {
		c.newRound()
	}
}

// windClockPause atura el rellotge mentre s'espera la persona; la funció
// que torna el torna a engegar.
func windClockPause(ctx context.Context) func() {
	if c, ok := ctx.Value(windClockKey{}).(*windTurnClock); ok {
		return c.pause()
	}
	return func() {}
}
