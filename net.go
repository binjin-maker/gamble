package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"
)

// Online tables. One player hosts: their copy of the game runs the table and everyone
// else is a thin client that shows what the host sends and sends back button presses.
// Chips are each player's own balance. No luck or upgrades apply here.

const netPre = "gamblr/v1/"

var netStart = time.Now()

func netNow() float64 { return time.Since(netStart).Seconds() }

type srvInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title,omitempty"` // the host's own name for the table
	Game  string `json:"game"`
	Info  string `json:"info"`
	Fee   int64  `json:"fee"`
	N     int    `json:"n"`
	Max   int    `json:"max"`
	Q     int    `json:"q"`
	TS    int64  `json:"ts"`
}

type nIn struct {
	T    string `json:"t"` // join, act, chat, bal, ping, leave
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	Bal  int64  `json:"bal,omitempty"`
	Skin int    `json:"skin,omitempty"`
	Fx   int    `json:"fx,omitempty"`
	Act  string `json:"act,omitempty"`
	Amt  int64  `json:"amt,omitempty"`
	Text string `json:"text,omitempty"`
	Seq  int    `json:"seq,omitempty"`
}

type nOut struct {
	T    string `json:"t"` // view, chat, no
	View *nView `json:"view,omitempty"`
	Text string `json:"text,omitempty"`
}

type nSeat struct {
	Name  string `json:"n"`
	Chips int64  `json:"c"`
	Bet   int64  `json:"b,omitempty"`
	Fold  bool   `json:"f,omitempty"`
	Out   bool   `json:"o,omitempty"` // seated but not dealt into this hand
	Cards []int  `json:"k,omitempty"` // 52 = face down
	Skin  int    `json:"s,omitempty"`
	Fx    int    `json:"x,omitempty"`
	Say   string `json:"y,omitempty"`
	Tag   string `json:"g,omitempty"`
	D     bool   `json:"d,omitempty"`
	W     bool   `json:"w,omitempty"` // wears the crown
	Net   int    `json:"q,omitempty"` // connection: 3 good, 2 lagging, 1 nearly gone
}

type nAct struct {
	ID    string `json:"id"`
	Label string `json:"l"`
	Min   int64  `json:"min,omitempty"`
	Max   int64  `json:"max,omitempty"` // > 0: this action takes an amount
	Step  int64  `json:"step,omitempty"`
}

type nView struct {
	Game   string   `json:"game"`
	Info   string   `json:"info"`
	Hand   string   `json:"hand,omitempty"`
	N      int      `json:"num"` // hand number
	Pot    int64    `json:"pot"`
	Board  []int    `json:"board,omitempty"`
	Seats  []nSeat  `json:"seats"`
	Turn   int      `json:"turn"`
	Left   float64  `json:"left,omitempty"`
	Me     int      `json:"me"`
	Queue  []string `json:"queue,omitempty"`
	Acts   []nAct   `json:"acts,omitempty"`
	Msg    string   `json:"msg,omitempty"`
	Chips  int64    `json:"chips"`
	BalSeq int      `json:"bseq"`
	Live   bool     `json:"live,omitempty"` // you have chips riding on this hand
	Max    int      `json:"max,omitempty"`
	Word   string   `json:"word,omitempty"` // what the stake is called
	Vote   int64    `json:"vote,omitempty"` // your vote for it
	Next   int64    `json:"next,omitempty"` // what the next hand will use
	Pick   bool     `json:"pick,omitempty"` // you may click your cards to discard
	Drop   []int    `json:"drop,omitempty"`
}

// ---- host ----

type nPlayer struct {
	id, name string
	chips    int64
	skin, fx int
	last     float64
	local    bool
	balSeq   int
	sat      float64
	bot      bool // a table-filler run by the host
	voteI    int  // which stake this player is voting for
	kick     bool // leaves when this hand is over
}

type hostGame interface {
	minChips() int64
	start(h *nHost, ps []*nPlayer, now float64)
	act(p *nPlayer, id string, amt int64, now float64)
	tick(now float64)
	over(now float64) bool
	live(p *nPlayer) bool
	drop(p *nPlayer, now float64)
	fill(v *nView, seats []*nPlayer, me *nPlayer, now float64)
	turnP() *nPlayer
	bot(p *nPlayer) (string, int64)
}

type nHost struct {
	info           srvInfo
	seats, queue   []*nPlayer
	game           hostGame
	mk             func() hostGame
	playing, dirty bool
	hands, dealer  int
	crown          *nPlayer // royalty: last sole winner
	bots           int      // how many empty seats bots may fill
	run            bool     // the host has started the game; hands deal themselves while it's on
	stakes         []int64  // what players can vote for
	defI           int      // where everyone's vote starts
	word           string
	mkS            func(int64) hostGame
	pend           func() // settings waiting for the hand to end
	kicked         []*nPlayer
	botP           *nPlayer
	botT           float64
	lastPub, lastL float64
}

// label is what the table is called in the list.
func (i srvInfo) label() string {
	if t := strings.TrimSpace(i.Title); t != "" {
		if len(t) > 22 {
			t = t[:22]
		}
		return t
	}
	return i.Name + "'s table"
}

func (h *nHost) find(id string) *nPlayer {
	for _, p := range append(append([]*nPlayer{}, h.seats...), h.queue...) {
		if p.id == id {
			return p
		}
	}
	return nil
}

// stake is the middle vote of the real players at the table.
func (h *nHost) stake() int64 {
	var vs []int
	for _, p := range h.seats {
		if !p.bot {
			vs = append(vs, p.voteI)
		}
	}
	if len(vs) == 0 {
		return h.stakes[h.defI]
	}
	sort.Ints(vs)
	return h.stakes[vs[(len(vs)-1)/2]]
}

func (h *nHost) vote(p *nPlayer, d int64) {
	if d > 0 {
		p.voteI++
	} else {
		p.voteI--
	}
	p.voteI = max(0, min(len(h.stakes)-1, p.voteI))
	if !h.playing {
		h.game = h.mk()
	}
	h.dirty = true
}

// config points the table at a game and resets everyone's vote to the host's pick.
func (h *nHost) config(def netGameDef, stI int) {
	h.stakes, h.defI, h.word, h.mkS = def.stakes, stI, def.word, def.mk
	h.mk = func() hostGame { return h.mkS(h.stake()) }
	for _, p := range append(append([]*nPlayer{}, h.seats...), h.queue...) {
		p.voteI = stI
	}
}

func (h *nHost) add(p *nPlayer, now float64) {
	p.voteI = h.defI
	if len(h.seats) < h.info.Max {
		p.sat = now
		h.seats = append(h.seats, p)
	} else {
		h.queue = append(h.queue, p)
	}
	h.dirty = true
}

func cut(ps []*nPlayer, p *nPlayer) []*nPlayer {
	out := ps[:0:0]
	for _, q := range ps {
		if q != p {
			out = append(out, q)
		}
	}
	return out
}

func (h *nHost) remove(p *nPlayer, now float64) {
	if h.playing {
		h.game.drop(p, now)
	}
	h.seats, h.queue = cut(h.seats, p), cut(h.queue, p)
	h.dirty = true
}

// rotate runs between hands: whoever is first in line takes a seat, and if the table is
// full the guest who has been sitting longest goes to the back of the line.
func (h *nHost) rotate(now float64) {
	if len(h.queue) == 0 {
		return
	}
	in := h.queue[0]
	if len(h.seats) >= h.info.Max {
		// the host never gives up their seat
		var out *nPlayer
		for _, p := range h.seats {
			if p.local {
				continue
			}
			if p.chips < h.game.minChips() { // broke players go first
				out = p
				break
			}
			if out == nil || p.sat < out.sat {
				out = p
			}
		}
		if out == nil {
			return
		}
		for i, p := range h.seats {
			if p == out {
				h.seats[i] = in
			}
		}
		h.queue = append(h.queue[1:], out)
	} else {
		h.seats = append(h.seats, in)
		h.queue = h.queue[1:]
	}
	in.sat = now
}

// between is the housekeeping that only happens with no hand running: kicks, new settings,
// and bots taking or giving up seats.
func (h *nHost) between(now float64) {
	for _, p := range append(append([]*nPlayer{}, h.seats...), h.queue...) {
		if p.kick {
			h.seats, h.queue = cut(h.seats, p), cut(h.queue, p)
			h.kicked = append(h.kicked, p)
			h.dirty = true
		}
	}
	if h.pend != nil {
		h.pend()
		h.pend, h.dirty = nil, true
	}
	nb := 0
	var last *nPlayer
	for _, p := range h.seats {
		if p.bot {
			nb++
			last = p
			if p.chips < h.game.minChips()*4 {
				p.chips = h.game.minChips() * 100
			}
		}
	}
	switch {
	case last != nil && (nb > h.bots || len(h.seats) > h.info.Max || (len(h.queue) > 0 && len(h.seats) >= h.info.Max)):
		// a bot leaves for a real player, or because it's no longer wanted
		h.seats = cut(h.seats, last)
		h.rotate(now)
		h.dirty = true
	case nb < h.bots && len(h.seats) < h.info.Max && len(h.queue) == 0:
		used := map[string]bool{}
		for _, p := range h.seats {
			used[p.name] = true
		}
		for _, n := range append(append([]string{}, botNames...), botExtras...) {
			if !used[n] {
				b := &nPlayer{id: "bot-" + n, name: n, bot: true, chips: h.game.minChips() * 100, sat: now}
				b.skin = rand.Intn(4)
				b.fx = rand.Intn(3)
				h.seats = append(h.seats, b)
				h.dirty = true
				break
			}
		}
	}
	// a smaller table sends its extra guests to the front of the line
	for len(h.seats) > h.info.Max {
		p := h.seats[len(h.seats)-1]
		if p.local {
			p = h.seats[len(h.seats)-2]
		}
		h.seats = cut(h.seats, p)
		h.queue = append([]*nPlayer{p}, h.queue...)
		h.dirty = true
	}
}

func (h *nHost) step(now float64) {
	if h.playing && h.game.over(now) {
		h.playing = false
		h.rotate(now)
		h.dirty = true
		if !h.run { // paused: clear the table
			h.game = h.mk()
		}
	}
	if !h.playing {
		h.between(now)
		var ps []*nPlayer
		for _, p := range h.seats {
			if p.chips >= h.game.minChips() && p.chips > 0 {
				ps = append(ps, p)
			}
		}
		if len(ps) >= 2 && h.run {
			h.game = h.mk()
			h.hands++
			h.playing, h.dirty = true, true
			h.game.start(h, ps, now)
		}
	}
	if h.playing {
		h.game.tick(now)
	}
}

func (h *nHost) view(me *nPlayer, now float64) *nView {
	v := &nView{Game: h.info.Game, N: h.hands, Turn: -1, Me: -1, Chips: me.chips, BalSeq: me.balSeq, Max: h.info.Max}
	v.Word, v.Vote, v.Next = h.word, h.stakes[me.voteI], h.stake()
	v.Seats = make([]nSeat, len(h.seats))
	for i, p := range h.seats {
		v.Seats[i] = nSeat{Name: p.name, Chips: p.chips, Skin: p.skin, Fx: p.fx, Net: 3}
		if !p.local && !p.bot { // how recently we heard from them
			switch age := now - p.last; {
			case age > 13:
				v.Seats[i].Net = 1
			case age > 7.5:
				v.Seats[i].Net = 2
			}
		}
		if p == me {
			v.Me = i
		}
	}
	for _, p := range h.queue {
		v.Queue = append(v.Queue, p.name)
	}
	h.game.fill(v, h.seats, me, now)
	if !h.playing {
		v.Acts, v.Turn = nil, -1
		if len(h.seats) < 2 {
			v.Msg = "Waiting for another player to join..."
		} else if !h.run {
			v.Msg = "Waiting for the host to start the game"
		} else if v.Msg == "" {
			v.Msg = "Waiting for players with enough chips..."
		}
	}
	v.Live = h.playing && h.game.live(me)
	return v
}

// ---- the scene ----

type netGameDef struct {
	name   string
	stakes []int64
	word   string // what the stake is called
	maxP   int
	mk     func(stake int64) hostGame
}

var netGames = []netGameDef{
	{"Texas Hold'em", []int64{10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000, 50000}, "Big blind", 5,
		func(st int64) hostGame { return &nhe{bb: st} }},
	{"Blackjack+ Competitive", []int64{10, 25, 50, 100, 250, 500, 1000, 5000, 10000, 50000}, "Ante", 5,
		func(st int64) hostGame { return &nbj{ante: st} }},
	{"Blackjack+ Royalty", []int64{10, 25, 50, 100, 250, 500, 1000, 5000, 10000, 50000}, "Ante", 5,
		func(st int64) hostGame { return &nbj{ante: st, royal: true} }},
	{"Five Card Draw", []int64{10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000, 50000}, "Big blind", 5,
		func(st int64) hostGame { return &nhe{bb: st, draw: true} }},
	{"Three Card Poker", []int64{10, 25, 50, 100, 250, 500, 1000, 5000, 10000, 50000}, "Ante", 5,
		func(st int64) hostGame { return &ntc{ante: st} }},
}

var netFees = []int64{0, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 50000, 100000}

type Net struct {
	mode     int // 0 browsing, 1 setting up a table, 2 at a table
	mq       *mqClient
	cid      string
	list     map[string]srvInfo
	gameI    int
	stI      int
	seats    int
	feeI     int
	botsN    int
	upT      float64 // when the table list started loading
	hostName string
	tname    string // table name being typed by the host

	setOpen bool              // host settings panel
	bub     map[string]string // chat bubbles over seats
	bubT    map[string]float64

	host   *nHost
	me     *nPlayer
	sid    string
	view   *nView
	viewT  float64
	chat   []string
	chatIn string
	joinT  float64
	pingT  float64

	synced int64 // the balance the host believes we have
	balSeq int
	balD   int64
	balT   float64
	acked  bool

	raise   int64
	raiseK  string
	cards   map[string]*vcard
	seen    map[string]bool
	bets    map[string]int64
	says    map[string]string
	sayT    map[string]float64
	lastMsg string
}

func newNet(a *App) Scene {
	s := &Net{cid: fmt.Sprintf("%08x%08x", rand.Uint32(), rand.Uint32()), list: map[string]srvInfo{}, seats: 5, stI: 1, botsN: 2}
	s.mq = mqDial("")
	s.mq.Sub(netPre + "list/+")
	return s
}

// status is the line shown on Discord.
func (s *Net) status() string {
	switch {
	case s.mode != 2:
		return "Multiplayer: browsing tables"
	case s.host != nil:
		return fmt.Sprintf("Multiplayer: hosting %s (%d at the table)", s.host.info.Game, len(s.host.seats))
	case s.view != nil:
		return "Multiplayer: " + s.view.Game + " at " + s.hostName
	}
	return "Multiplayer: joining a table"
}

func (s *Net) Idle() bool { return s.mode != 2 || s.view == nil || !s.view.Live }

func (s *Net) topic(part string) string { return netPre + "s/" + s.sid + "/" + part }

func (s *Net) Close(a *App) {
	if s.mode == 2 {
		if s.host != nil {
			s.mq.Pub(netPre+"list/"+s.sid, nil, true)
		} else {
			s.sendIn(nIn{T: "leave"})
		}
	}
	s.mq.Close()
	a.focus = nil
}

func (s *Net) sendIn(m nIn) {
	m.ID = s.cid
	b, _ := json.Marshal(m)
	s.mq.Pub(s.topic("in"), b, false)
}

func (s *Net) say(line string) {
	// "Name: text" also pops up as a bubble over that player's seat
	if i := strings.Index(line, ": "); i > 0 && s.bub != nil {
		t := line[i+2:]
		if len(t) > 44 {
			t = t[:44] + "..."
		}
		s.bub[line[:i]], s.bubT[line[:i]] = t, netNow()
	}
	s.chat = append(s.chat, line)
	if len(s.chat) > 40 {
		s.chat = s.chat[len(s.chat)-40:]
	}
}

func cleanName(n string) string {
	n = strings.TrimSpace(n)
	if len(n) > 14 {
		n = n[:14]
	}
	if n == "" {
		n = "Player"
	}
	return n
}

// open starts hosting a table with the chosen settings.
func (s *Net) open(a *App) {
	def := netGames[s.gameI]
	st := def.stakes[s.stI]
	s.sid = s.cid
	s.mq.Close()
	s.mq = mqDial(netPre + "list/" + s.sid)
	s.mq.Sub(s.topic("in"))
	s.me = &nPlayer{id: s.cid, name: cleanName(a.name), chips: a.bal, skin: a.skin, fx: a.fx, local: true}
	s.host = &nHost{bots: s.botsN}
	s.host.config(def, s.stI)
	_ = st
	s.host.info = srvInfo{ID: s.sid, Name: s.me.name, Title: strings.TrimSpace(s.tname), Game: def.name, Fee: netFees[s.feeI], Max: min(s.seats, def.maxP)}
	s.host.game = s.host.mk()
	s.host.add(s.me, netNow())
	s.mode = 2
	s.resetTable()
	s.say("Table open. Press Start game when you're ready.")
}

func (s *Net) resetTable() {
	s.view, s.chat, s.chatIn = nil, nil, ""
	s.cards, s.seen, s.bets = map[string]*vcard{}, map[string]bool{}, map[string]int64{}
	s.says, s.sayT = map[string]string{}, map[string]float64{}
	s.bub, s.bubT, s.setOpen = map[string]string{}, map[string]float64{}, false
	s.acked, s.balSeq, s.balD = false, 0, 0
	s.viewT = netNow()
}

func (s *Net) join(a *App, id string) {
	s.sid, s.mode, s.host = id, 2, nil
	s.hostName = s.list[id].label()
	s.resetTable()
	s.synced = a.bal
	s.mq.Sub(s.topic("out"))
	s.mq.Sub(s.topic("p/" + s.cid))
	s.joinT = 0
}

func (s *Net) toBrowser(a *App, why string) {
	if why != "" {
		a.say(why)
	}
	s.mq.Close()
	s.mq = mqDial("")
	s.mq.Sub(netPre + "list/+")
	s.mode, s.host, s.view, s.upT = 0, nil, nil, 0
	s.list = map[string]srvInfo{}
	a.focus = nil
}

// Tick runs from Update so a hosted table keeps going even when the window isn't drawn.
func (s *Net) Tick(a *App) {
	now := netNow()
	var msgs []mqMsg
	for more := true; more; {
		select {
		case m := <-s.mq.In:
			msgs = append(msgs, m)
		default:
			more = false
		}
	}
	switch {
	case s.mode != 2:
		for _, m := range msgs {
			if !strings.HasPrefix(m.topic, netPre+"list/") {
				continue
			}
			id := m.topic[len(netPre+"list/"):]
			var inf srvInfo
			if len(m.data) == 0 || json.Unmarshal(m.data, &inf) != nil {
				delete(s.list, id)
				continue
			}
			inf.ID = id
			s.list[id] = inf
		}
	case s.host != nil:
		s.hostTick(a, msgs, now)
	default:
		s.clientTick(a, msgs, now)
	}
}

func (s *Net) hostTick(a *App, msgs []mqMsg, now float64) {
	h := s.host
	s.me.chips, s.me.last, s.me.skin, s.me.fx = a.bal, now, a.skin, a.fx
	for _, m := range msgs {
		var in nIn
		if m.topic != s.topic("in") || json.Unmarshal(m.data, &in) != nil || in.ID == "" || in.ID == s.cid {
			continue
		}
		p := h.find(in.ID)
		if p == nil {
			if in.T != "join" {
				continue
			}
			p = &nPlayer{id: in.ID, name: cleanName(in.Name), chips: max(0, in.Bal), skin: in.Skin, fx: in.Fx, last: now}
			if in.Skin < 0 || in.Skin >= len(skins) {
				p.skin = 0
			}
			if in.Fx < 0 || in.Fx >= len(effects) {
				p.fx = 0
			}
			if p.chips < h.info.Fee {
				b, _ := json.Marshal(nOut{T: "no", Text: "You can't afford this table's entrance fee."})
				s.mq.Pub(s.topic("p/"+p.id), b, false)
				continue
			}
			// the entrance fee goes straight to the host
			p.chips -= h.info.Fee
			s.me.chips += h.info.Fee
			h.add(p, now)
			line := p.name + " joined"
			if h.info.Fee > 0 {
				line += " (paid " + fmtN(h.info.Fee) + ")"
			}
			s.chatOut(line)
			continue
		}
		p.last = now
		switch in.T {
		case "act":
			if in.Act == "vote" {
				h.vote(p, in.Amt)
			} else if h.playing {
				h.game.act(p, in.Act, in.Amt, now)
			}
		case "chat":
			if t := strings.TrimSpace(in.Text); t != "" {
				if len(t) > 90 {
					t = t[:90]
				}
				s.chatOut(p.name + ": " + t)
			}
		case "bal":
			if in.Seq > p.balSeq {
				p.balSeq, p.chips = in.Seq, max(0, p.chips+in.Amt)
				h.dirty = true
			}
		case "leave":
			h.remove(p, now)
			s.chatOut(p.name + " left")
		}
	}
	for _, p := range append(append([]*nPlayer{}, h.seats...), h.queue...) {
		if !p.local && !p.bot && now-p.last > 20 {
			h.remove(p, now)
			s.chatOut(p.name + " lost connection")
		}
	}
	h.step(now)
	for _, p := range h.kicked {
		if !p.bot {
			b, _ := json.Marshal(nOut{T: "no", Text: "The host removed you from the table."})
			s.mq.Pub(s.topic("p/"+p.id), b, false)
		}
		s.chatOut(p.name + " was removed by the host")
	}
	h.kicked = nil
	// bots take a moment, then play their turn
	if p := h.game.turnP(); h.playing && p != nil && p.bot {
		if h.botP != p {
			h.botP, h.botT = p, now+1.1+rand.Float64()*1.7
		} else if now >= h.botT {
			h.botP = nil
			id, amt := h.game.bot(p)
			h.game.act(p, id, amt, now)
		}
	} else {
		h.botP = nil
	}
	a.bal = s.me.chips
	if h.dirty || now-h.lastPub > 2 {
		h.dirty, h.lastPub = false, now
		s.view, s.viewT = h.view(s.me, now), now
		for _, p := range append(append([]*nPlayer{}, h.seats...), h.queue...) {
			if !p.local && !p.bot {
				b, _ := json.Marshal(nOut{T: "view", View: h.view(p, now)})
				s.mq.Pub(s.topic("p/"+p.id), b, false)
			}
		}
	}
	if now-h.lastL > 6 {
		h.lastL = now
		h.info.N, h.info.Q, h.info.TS = len(h.seats), len(h.queue), time.Now().Unix()
		v := &nView{}
		v.Seats = make([]nSeat, len(h.seats))
		h.game.fill(v, h.seats, nil, now)
		h.info.Info = v.Info
		b, _ := json.Marshal(h.info)
		s.mq.Pub(netPre+"list/"+s.sid, b, true)
	}
}

func (s *Net) chatOut(line string) {
	s.say(line)
	b, _ := json.Marshal(nOut{T: "chat", Text: line})
	s.mq.Pub(s.topic("out"), b, false)
}

func (s *Net) clientTick(a *App, msgs []mqMsg, now float64) {
	for _, m := range msgs {
		var o nOut
		if json.Unmarshal(m.data, &o) != nil {
			continue
		}
		switch {
		case o.T == "chat" && m.topic == s.topic("out"):
			s.say(o.Text)
		case o.T == "no":
			s.toBrowser(a, o.Text)
			return
		case o.T == "view" && o.View != nil && m.topic == s.topic("p/"+s.cid):
			s.view, s.viewT, s.acked = o.View, now, true
			if o.View.BalSeq == s.balSeq { // the host has seen every change we reported
				a.bal += o.View.Chips - s.synced
				s.synced = o.View.Chips
			}
		}
	}
	if !s.acked {
		if now-s.joinT > 2 {
			s.joinT = now
			s.sendIn(nIn{T: "join", Name: cleanName(a.name), Bal: a.bal, Skin: a.skin, Fx: a.fx})
		}
		if now-s.viewT > 14 {
			s.toBrowser(a, "Couldn't reach that table.")
		}
		return
	}
	if now-s.viewT > 14 {
		s.toBrowser(a, "Lost connection to the host.")
		return
	}
	if now-s.pingT > 5 {
		s.pingT = now
		s.sendIn(nIn{T: "ping"})
	}
	// tell the host about chips we gained or lost outside the table (a refill, say)
	if s.view.BalSeq == s.balSeq && a.bal != s.synced && !s.view.Live {
		s.balSeq++
		s.balD = a.bal - s.synced
		s.synced, s.balT = a.bal, 0
	}
	if s.view.BalSeq < s.balSeq && now-s.balT > 1.5 {
		s.balT = now
		s.sendIn(nIn{T: "bal", Amt: s.balD, Seq: s.balSeq})
	}
}

func (s *Net) act(a *App, id string, amt int64) {
	if s.host != nil {
		if id == "vote" {
			s.host.vote(s.me, amt)
		} else if s.host.playing {
			// keep the host's own chips and balance in step around the move
			s.me.chips = a.bal
			s.host.game.act(s.me, id, amt, netNow())
			a.bal = s.me.chips
		}
		return
	}
	s.sendIn(nIn{T: "act", Act: id, Amt: amt})
}

func (s *Net) sendChat(a *App) {
	t := strings.TrimSpace(s.chatIn)
	s.chatIn = ""
	s.sendText(t)
}

func (s *Net) sendText(t string) {
	if t == "" {
		return
	}
	if s.host != nil {
		s.chatOut(s.me.name + ": " + t)
	} else {
		s.sendIn(nIn{T: "chat", Text: t})
	}
}

// ---- drawing ----

func (s *Net) Frame(a *App) {
	if a.topBar("Online") {
		a.setScene(a.menu)
		return
	}
	switch s.mode {
	case 0:
		s.frameBrowse(a)
	case 1:
		s.frameSetup(a)
	default:
		s.frameTable(a)
	}
}

func (s *Net) frameBrowse(a *App) {
	otxt("Online Tables", 640, 124, 40, cGold, 0)
	st := "Connecting to the relay..."
	if s.mq.Up() {
		st = "Playing as " + cleanName(a.name) + "  ·  change your name in the Shop"
	}
	txt(st, 640, 162, 17, rgba(255, 255, 255, 170), 0)
	var ls []srvInfo
	now := time.Now().Unix()
	for _, inf := range s.list {
		if d := now - inf.TS; d < 45 && d > -45 { // hosts refresh their listing every few seconds
			ls = append(ls, inf)
		}
	}
	sort.Slice(ls, func(i, j int) bool { return ls[i].Name+ls[i].ID < ls[j].Name+ls[j].ID })
	if len(ls) == 0 && s.mq.Up() {
		if s.upT == 0 {
			s.upT = netNow()
		}
		if netNow()-s.upT < 5 { // listings trickle in for a few seconds after connecting
			txt("Searching for tables"+strings.Repeat(".", 1+int(a.now*2)%3), 640, 330, 24, rgba(255, 255, 255, 170), 0)
		} else {
			txt("No tables open right now. Host one!", 640, 330, 24, rgba(255, 255, 255, 150), 0)
		}
	}
	for i, inf := range ls {
		if i >= 6 {
			break
		}
		y := 190 + float64(i)*68
		sprite(fmt.Sprint("nrow|", inf.label(), inf.Game, inf.Info, inf.N, inf.Max, inf.Q, inf.Fee), 150, y, 980, 62, func() {
			rrect(0, 0, 980, 58, 12, rgba(0, 0, 0, 110))
			rrectS(0, 0, 980, 58, 12, 1.5, rgba(255, 215, 80, 110))
			tsz := 24.0
			if w := txtW(inf.label(), tsz); w > 290 {
				tsz *= 290 / w
			}
			otxtRaw(inf.label(), 22, 29, tsz, cWhite, -1)
			who := fmt.Sprintf("%d/%d seated", inf.N, inf.Max)
			if inf.Q > 0 {
				who += fmt.Sprintf(", %d waiting", inf.Q)
			}
			txt(inf.Game+"  ·  "+inf.Info+"  ·  "+who, 330, 30, 17, rgba(255, 255, 255, 200), -1)
		})
		lbl := "Join"
		if inf.Fee > 0 {
			lbl = "Join  ·  fee " + fmtN(inf.Fee)
		}
		if a.button(lbl, 920, y+7, 200, 44, s.mq.Up() && a.bal > 0 && a.bal >= inf.Fee) {
			s.join(a, inf.ID)
			return
		}
	}
	if a.button("Host a table", 510, 628, 260, 64, s.mq.Up()) {
		s.mode = 1
	}
}

func (a *App) stepper(label, val string, y float64, canDn, canUp bool) int {
	txt(label, 440, y+22, 22, rgba(255, 255, 255, 200), 1)
	d := 0
	if a.button("-", 460, y, 46, 44, canDn) {
		d = -1
	}
	sprite(fmt.Sprint("stepv|", val), 516, y, 330, 44, func() {
		rrect(0, 0, 330, 44, 10, rgba(0, 0, 0, 120))
		sz := 22.0
		if w := txtW(val, sz); w > 306 {
			sz *= 306 / w
		}
		otxtRaw(val, 165, 22, sz, cGold, 0)
	})
	if a.button("+", 856, y, 46, 44, canUp) {
		d = 1
	}
	return d
}

// settingsRows draws the table options; shared by the setup screen and the host's panel.
func (s *Net) settingsRows(a *App, y float64) {
	txt("Table name", 440, y+20, 22, rgba(255, 255, 255, 200), 1)
	a.field(&s.tname, 516, y, 330, 40, 22, cleanName(a.name)+"'s table")
	y += 48
	def := netGames[s.gameI]
	s.gameI = (s.gameI + a.stepper("Game", def.name, y, true, true) + len(netGames)) % len(netGames)
	def = netGames[s.gameI]
	s.stI = max(0, min(len(def.stakes)-1, s.stI))
	s.stI += a.stepper(def.word, fmtN(def.stakes[s.stI]), y+50, s.stI > 0, s.stI < len(def.stakes)-1)
	s.seats = max(2, min(def.maxP, s.seats))
	s.seats += a.stepper("Seats", fmt.Sprint(s.seats), y+100, s.seats > 2, s.seats < def.maxP)
	s.feeI += a.stepper("Entrance fee", fmtN(netFees[s.feeI]), y+150, s.feeI > 0, s.feeI < len(netFees)-1)
	bl := "None"
	if s.botsN > 0 {
		bl = fmt.Sprintf("Up to %d fill empty seats", s.botsN)
	}
	s.botsN += a.stepper("Bots", bl, y+200, s.botsN > 0, s.botsN < 4)
}

func (s *Net) frameSetup(a *App) {
	otxt("Host a Table", 640, 124, 40, cGold, 0)
	s.settingsRows(a, 158)
	txt("The fee is paid to you by everyone who joins. Extra players wait in line and rotate in each round; you always keep your seat.", 640, 476, 16, rgba(255, 255, 255, 170), 0)
	txt("Bots keep the table busy and give up their seat when a real player wants it. Chips are everyone's own balance.", 640, 496, 16, rgba(255, 255, 255, 170), 0)
	txt("Luck and upgrades don't work at online tables. You can change all of this later from Table settings.", 640, 520, 16, rgba(255, 255, 255, 170), 0)
	if a.button("Back", 400, 628, 180, 64, true) {
		s.mode = 0
	}
	if a.button("Open table", 620, 628, 260, 64, s.mq.Up() && a.bal > 0) {
		s.open(a)
	}
}

// applySettings queues the chosen options; the table switches over between hands.
func (s *Net) applySettings() {
	h, def := s.host, netGames[s.gameI]
	stI, st, seats, fee, bots := s.stI, def.stakes[s.stI], min(s.seats, def.maxP), netFees[s.feeI], s.botsN
	h.info.Title, h.lastL = strings.TrimSpace(s.tname), 0 // a new name can go out straight away
	h.pend = func() {
		h.config(def, stI)
		h.info.Game, h.info.Max, h.info.Fee, h.bots = def.name, seats, fee, bots
		h.game, h.crown, h.lastL = h.mk(), nil, 0
	}
	s.chatOut("The host changed the table: " + def.name + ", " + strings.ToLower(def.word) + " " + fmtN(st) + ".")
}

// frameSettings is the host's panel: table options and who to remove.
func (s *Net) frameSettings(a *App) {
	h := s.host
	sprite("setbg", 240, 96, 800, 610, func() {
		rrect(0, 0, 800, 610, 16, rgb(10, 24, 14))
		rrectS(1, 1, 798, 608, 15, 2, cGold)
	})
	otxt("Table settings", 640, 126, 30, cGold, 0)
	s.settingsRows(a, 150)
	txt("Changes and removals take effect when the current hand is over.", 640, 456, 15, rgba(255, 255, 255, 170), 0)
	i := 0
	for _, p := range append(append([]*nPlayer{}, h.seats...), h.queue...) {
		if p.local || i >= 5 {
			continue
		}
		y := 472 + float64(i)*34
		tag := ""
		if p.bot {
			tag = "  (bot)"
		}
		txt(p.name+tag, 470, y+15, 19, cWhite, 1)
		if p.kick {
			txt("leaving after this hand", 500, y+15, 17, rgb(255, 170, 170), -1)
		} else if a.button("Remove", 500, y, 130, 30, true) {
			p.kick = true
		}
		i++
	}
	if i == 0 {
		txt("Nobody else is here yet.", 640, 490, 18, rgba(255, 255, 255, 150), 0)
	}
	if a.button("Apply", 470, 650, 160, 46, true) {
		s.applySettings()
		s.setOpen = false
	}
	if a.button("Close", 650, 650, 160, 46, true) {
		s.setOpen = false
	}
}

// seat spots: you at the bottom, the rest clockwise from the lower left
var netSpots = [][2]float64{{640, 500}, {175, 400}, {270, 208}, {1010, 208}, {1105, 400}}
var netOrder = [][]int{nil, {0}, {0, 2}, {0, 2, 3}, {0, 1, 2, 4}, {0, 1, 2, 3, 4}}

func (s *Net) card(a *App, key string, id, skin int, x, y, sc, rot float64, mine, dropped bool) {
	c := s.cards[key]
	if c == nil {
		c = newV(id, x, y, false)
		c.house = !mine
		s.cards[key] = c
	}
	c.c, c.up, c.skin = id, id != 52, skin
	if id == 52 {
		c.f = 0
	}
	c.tx, c.ty, c.sc, c.rot, c.dim = x, y, sc, rot, dropped
	if dropped { // marked to throw away: slides down and greys out
		c.ty += 22
	}
	s.seen[key] = true
	c.draw(a)
}

func (s *Net) frameTable(a *App) {
	v := s.view
	if v == nil {
		otxt("Joining the table...", 640, 330, 34, cWhite, 0)
		return
	}
	now := netNow()
	s.seen = map[string]bool{}
	// the table itself: a wooden rail around the felt
	sprite("ntable", 96, 104, 1088, 458, func() {
		oval := func(rx, ry, dy float64, c col) {
			var pts []float64
			for k := 0; k < 72; k++ {
				t := float64(k) / 72 * 2 * math.Pi
				pts = append(pts, 544+math.Cos(t)*rx, 225+dy+math.Sin(t)*ry)
			}
			poly(c, pts...)
		}
		oval(540, 221, 6, rgba(0, 0, 0, 70))
		oval(536, 217, 0, rgb(66, 36, 16))
		oval(526, 207, 0, rgb(104, 60, 28))
		oval(506, 187, 0, rgb(8, 62, 26))
		oval(500, 181, 0, rgb(14, 98, 42))
		oval(380, 120, 0, rgba(255, 255, 255, 9))
	})
	txt(v.Game+"  ·  "+v.Info, 20, 102, 17, rgba(255, 255, 255, 170), -1)
	if len(v.Queue) > 0 {
		txt("In line: "+strings.Join(v.Queue, ", "), 1260, 142, 17, rgba(255, 255, 255, 170), 1)
	}
	if v.Pot > 0 {
		chipStack(640, 104, 18, v.Pot)
		otxt(fmtN(v.Pot), 640, 156, 46, cWhite, 0)
	}
	for k, id := range v.Board {
		x := 640 + (float64(k)-float64(len(v.Board)-1)/2)*96
		s.card(a, fmt.Sprint("b", v.N, k), id, skinIdx(tbl().house), x, 262, 0.8, 0, false, false)
	}
	n := len(v.Seats)
	base := max(v.Me, 0)
	clock := ""
	for i, st := range v.Seats {
		if n > 5 {
			break
		}
		sp := netSpots[netOrder[n][(i-base+n)%n]]
		x, y := sp[0], sp[1]
		me := i == v.Me
		sc, gap, w := 0.62, 30.0, 150.0
		if me {
			sc, gap, w = 0.9, 54, 190
		}
		if len(st.Cards) > 3 { // five-card hands need a tighter fan beside the table
			gap *= 0.72
		}
		dropped := map[int]bool{}
		if me {
			for _, k := range v.Drop {
				dropped[k] = true
			}
			if v.Pick && a.click { // click a card to mark it; the top-most one under the pointer wins
				for k := len(st.Cards) - 1; k >= 0; k-- {
					d := float64(k) - float64(len(st.Cards)-1)/2
					if a.hot(x+d*gap-CW*sc/2, y-64*sc-8-CH*sc/2, CW*sc, CH*sc+24) {
						s.act(a, "card", int64(k))
						break
					}
				}
			}
		}
		for k, id := range st.Cards {
			d := float64(k) - float64(len(st.Cards)-1)/2
			s.card(a, fmt.Sprint("s", v.N, st.Name, k, id == 52), id, st.Skin, x+d*gap, y-64*sc-8, sc, d*0.15, me, dropped[k])
		}
		if v.Turn == i {
			sprite(fmt.Sprint("turn|", w), x-w/2-9, y-9, w+18, 92, func() { rrectS(4, 4, w+10, 84, 8, 4, cGold) })
			if left := v.Left - (now - s.viewT); v.Left > 0 && !me {
				txt(fmt.Sprintf("%.0fs", max(0, left)), x, y+88, 15, rgba(255, 255, 255, 170), 0)
			} else if v.Left > 0 {
				clock = fmt.Sprintf("%.0fs to act", max(0, left))
			}
		}
		plaque(x, y, w, fmtN(st.Chips), st.Name, me)
		if q := st.Net; q > 0 {
			if me && s.host == nil { // your own link is judged by how fresh the host's updates are
				q = 3
				if age := now - s.viewT; age > 9 {
					q = 1
				} else if age > 4.5 {
					q = 2
				}
			}
			sprite(fmt.Sprint("sig|", q), x-w*0.36-19, y+48, 16, 18, func() {
				c := []col{rgb(0, 0, 0), rgb(235, 70, 60), rgb(250, 200, 60), rgb(90, 220, 110)}[q]
				for k := 0; k < 3; k++ {
					bc := c
					if k >= q {
						bc = rgba(255, 255, 255, 50)
					}
					rect(1+float64(k)*5, 13-float64(k)*5, 3.5, 4+float64(k)*5, bc)
				}
			})
		}
		seatPile(x, y, w, st.Chips)
		if st.D {
			sprite("dbtn", x+w/2-12, y+38, 36, 36, func() {
				circle(18, 18, 17, rgb(205, 20, 20))
				circle(18, 18, 12, cWhite)
				txt("D", 18, 18, 18, cBlack, 0)
			})
		}
		if st.W {
			sprite("crown", x-w/2-30, y+42, 44, 30, func() {
				poly(rgb(150, 100, 0), 2, 28, 2, 8, 12, 18, 22, 2, 32, 18, 42, 8, 42, 28)
				poly(cGold, 4, 26, 4, 12, 13, 21, 22, 6, 31, 21, 40, 12, 40, 26)
			})
		}
		bx, by := x+(640-x)*0.3, y+(300-y)*0.3-30
		if x == 640 {
			bx, by = 830, 470
		}
		key := fmt.Sprint(v.N, st.Name)
		if st.Bet > s.bets[key] { // chips slide in, wearing that player's move effect
			f := a.fly(pileCols(st.Bet - s.bets[key])[0].d, x, y+20, bx, by, 16, 15, 0, func() { sfx("chip") })
			f.noFx, f.fx = !me, st.Fx
		}
		s.bets[key] = st.Bet
		if st.Bet > 0 {
			chipStack(bx, by, 15, st.Bet)
			otxt(fmtN(st.Bet), bx, by+28, 18, cWhite, 0)
		}
		if st.Say != s.says[key] {
			s.says[key], s.sayT[key] = st.Say, a.now
		}
		// something they typed in chat floats over their seat for a few seconds
		chatting := s.bub[st.Name] != "" && now-s.bubT[st.Name] < 4.5
		if chatting && me {
			pill(s.bub[st.Name], x, y-150, 18, cWhite, cBlack)
		} else if chatting && x > 640 {
			bubble(s.bub[st.Name], x-72, y-58, -1, 0)
		} else if chatting {
			bubble(s.bub[st.Name], x+72, y-58, 1, 0)
		}
		switch {
		case st.Tag != "":
			pill(st.Tag, x, y-26, 17, rgba(0, 0, 0, 190), cGold)
		case st.Fold:
			pill("Folded", x, y-26, 17, rgba(0, 0, 0, 190), rgb(200, 200, 200))
		case st.Out:
			pill("Next hand", x, y-26, 16, rgba(0, 0, 0, 150), rgb(200, 200, 200))
		case st.Say != "" && a.now-s.sayT[key] < 2.8 && !chatting:
			if me {
				pill(st.Say, x, y-150, 19, rgba(0, 0, 0, 170), cGold)
			} else if x > 640 {
				bubble(st.Say, x-72, y-58, -1, 0)
			} else {
				bubble(st.Say, x+72, y-58, 1, 0)
			}
		}
	}
	for k := range s.cards {
		if !s.seen[k] {
			delete(s.cards, k)
		}
	}
	// empty chairs
	if free := v.Max - n; free > 0 && n <= 5 {
		used := map[int]bool{}
		for _, k := range netOrder[n] {
			used[k] = true
		}
		for k := 1; k < 5 && free > 0; k++ {
			if !used[k] {
				sprite("openseat", netSpots[k][0]-72, netSpots[k][1]+4, 144, 60, func() {
					rrect(0, 0, 144, 56, 8, rgba(0, 0, 0, 70))
					rrectS(1, 1, 142, 54, 7, 1.5, rgba(255, 255, 255, 60))
					txt("Open seat", 72, 28, 17, rgba(255, 255, 255, 130), 0)
				})
				free--
			}
		}
	}
	if v.Msg != "" {
		banner(v.Msg, 346, 24, cGold)
		if v.Msg != s.lastMsg {
			// the pot slides over to whoever won it
			for i, st := range v.Seats {
				if n <= 5 && (strings.Contains(st.Tag, "+") || strings.HasPrefix(st.Tag, "Wins")) {
					sp := netSpots[netOrder[n][(i-base+n)%n]]
					a.potTo(640, 104, sp[0], sp[1]+24, max(v.Pot, 1), i == v.Me)
					sfx("win")
				}
			}
		}
	}
	s.lastMsg = v.Msg
	if v.Me < 0 {
		line := "You're watching."
		for i, q := range v.Queue {
			if q == cleanName(a.name) {
				line = fmt.Sprintf("You're #%d in line - you rotate in between rounds.", i+1)
			}
		}
		txt(line, 640, 600, 20, rgb(150, 205, 255), 0)
	} else {
		line := v.Hand
		if v.Pick {
			line = "Click up to 3 cards to throw away"
		}
		if clock != "" && line != "" {
			line += "  ·  " + clock
		} else if clock != "" {
			line = clock
		}
		txt(line, 640, 598, 19, cGold, 0)
	}
	if v.Word != "" && v.Me >= 0 && !s.setOpen {
		// everyone seated votes on the stake; the middle vote is what gets played
		txt(v.Word+" vote", 20, 128, 15, rgba(255, 255, 255, 170), -1)
		if a.button("-", 20, 140, 34, 30, true) {
			s.act(a, "vote", -1)
		}
		sprite(fmt.Sprint("votev|", v.Vote), 58, 140, 100, 30, func() {
			rrect(0, 0, 100, 30, 8, rgba(0, 0, 0, 120))
			otxtRaw(fmtN(v.Vote), 50, 15, 18, cGold, 0)
		})
		if a.button("+", 162, 140, 34, 30, true) {
			s.act(a, "vote", 1)
		}
		txt("next hand: "+fmtN(v.Next), 20, 184, 15, rgba(255, 255, 255, 170), -1)
	}
	if s.host != nil {
		if s.setOpen {
			s.frameSettings(a)
			return
		}
		if a.button("Table settings", 1096, 92, 164, 34, true) {
			s.setOpen = true
		}
		// the host deals the first hand, and can pause the table again between hands
		h := s.host
		switch {
		case h.run && h.playing:
			if a.button("Pause after hand", 916, 92, 172, 34, true) {
				h.run = false
			}
		case !h.run && h.playing:
			txt("pausing after this hand", 1086, 109, 16, rgb(255, 200, 90), 1)
		case !h.run:
			ready := 0
			for _, p := range h.seats {
				if p.chips >= h.game.minChips() && p.chips > 0 {
					ready++
				}
			}
			if a.button("Start game", 530, 250, 220, 60, ready >= 2) {
				h.run, h.dirty = true, true
			}
		}
	}
	s.frameActs(a, v)
	s.frameChat(a)
}

func (s *Net) frameActs(a *App, v *nView) {
	x := 500.0
	for _, ac := range v.Acts {
		if ac.Max == 0 {
			w := 150.0
			if len(ac.Label) > 6 {
				w = 210
			}
			if a.button(ac.Label, x, 640, w, 60, true) {
				s.act(a, ac.ID, 0)
			}
			x += w + 10
			continue
		}
		// an amount picker; it resets whenever the legal range changes
		if k := fmt.Sprint(v.N, ac.Min, ac.Max); k != s.raiseK {
			s.raiseK, s.raise = k, ac.Min
		}
		s.raise = max(ac.Min, min(ac.Max, s.raise))
		if a.button("-", 930, 592, 46, 40, s.raise > ac.Min) {
			s.raise = max(ac.Min, s.raise-ac.Step)
		}
		if a.button("+", 982, 592, 46, 40, s.raise < ac.Max) {
			s.raise = min(ac.Max, s.raise+ac.Step)
		}
		if a.button("1/2 Pot", 1034, 592, 80, 40, true) {
			s.raise = max(ac.Min, min(ac.Max, v.Pot/2))
		}
		if a.button("Pot", 1120, 592, 60, 40, true) {
			s.raise = max(ac.Min, min(ac.Max, v.Pot))
		}
		if a.button("Max", 1186, 592, 64, 40, true) {
			s.raise = ac.Max
		}
		lbl := ac.Label + " " + fmtN(s.raise)
		if s.raise == ac.Max {
			lbl = "All in " + fmtN(s.raise)
		}
		if a.button(lbl, 930, 640, 320, 60, true) {
			s.act(a, ac.ID, s.raise)
		}
	}
}

func (s *Net) frameChat(a *App) {
	sprite("chatbg", 14, 548, 400, 160, func() { rrect(0, 0, 400, 160, 10, rgba(0, 0, 0, 120)) })
	var lines []string
	for _, c := range s.chat {
		lines = append(lines, wrapText(c, 15, 376)...)
	}
	if len(lines) > 6 {
		lines = lines[len(lines)-6:]
	}
	for i, l := range lines {
		txt(l, 24, 562+float64(i)*19, 15, rgba(255, 255, 255, 220), -1)
	}
	// one-click reactions
	for i, e := range []string{"GG", "Nice!", "LOL", "Oof"} {
		if a.button(e, 14+float64(i)*101, 512, 96, 30, true) {
			s.sendText(e)
		}
	}
	if a.field(&s.chatIn, 20, 674, 388, 28, 90, "Click here to chat, Enter to send") {
		s.sendChat(a)
	}
}
