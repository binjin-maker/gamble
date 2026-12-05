package main

import (
	"encoding/json"
	"fmt"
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
	ID   string `json:"id"`
	Name string `json:"name"`
	Game string `json:"game"`
	Info string `json:"info"`
	Fee  int64  `json:"fee"`
	N    int    `json:"n"`
	Max  int    `json:"max"`
	Q    int    `json:"q"`
	TS   int64  `json:"ts"`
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
}

type nHost struct {
	info           srvInfo
	seats, queue   []*nPlayer
	game           hostGame
	mk             func() hostGame
	playing, dirty bool
	hands, dealer  int
	crown          *nPlayer // royalty: last sole winner
	lastPub, lastL float64
}

func (h *nHost) find(id string) *nPlayer {
	for _, p := range append(append([]*nPlayer{}, h.seats...), h.queue...) {
		if p.id == id {
			return p
		}
	}
	return nil
}

func (h *nHost) add(p *nPlayer, now float64) {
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

func (h *nHost) step(now float64) {
	if h.playing && h.game.over(now) {
		h.playing = false
		h.rotate(now)
		h.dirty = true
	}
	if !h.playing {
		var ps []*nPlayer
		for _, p := range h.seats {
			if p.chips >= h.game.minChips() && p.chips > 0 {
				ps = append(ps, p)
			}
		}
		if len(ps) >= 2 {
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
	v := &nView{Game: h.info.Game, N: h.hands, Turn: -1, Me: -1, Chips: me.chips, BalSeq: me.balSeq}
	v.Seats = make([]nSeat, len(h.seats))
	for i, p := range h.seats {
		v.Seats[i] = nSeat{Name: p.name, Chips: p.chips, Skin: p.skin, Fx: p.fx}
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
}

var netFees = []int64{0, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 50000, 100000}

type Net struct {
	mode  int // 0 browsing, 1 setting up a table, 2 at a table
	mq    *mqClient
	cid   string
	list  map[string]srvInfo
	gameI int
	stI   int
	seats int
	feeI  int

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
	s := &Net{cid: fmt.Sprintf("%08x%08x", rand.Uint32(), rand.Uint32()), list: map[string]srvInfo{}, seats: 5, stI: 1}
	s.mq = mqDial("")
	s.mq.Sub(netPre + "list/+")
	return s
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
	s.host = &nHost{mk: func() hostGame { return def.mk(st) }}
	s.host.info = srvInfo{ID: s.sid, Name: s.me.name, Game: def.name, Fee: netFees[s.feeI], Max: min(s.seats, def.maxP)}
	s.host.game = s.host.mk()
	s.host.add(s.me, netNow())
	s.mode = 2
	s.resetTable()
	s.say("Table open. Waiting for players...")
}

func (s *Net) resetTable() {
	s.view, s.chat, s.chatIn = nil, nil, ""
	s.cards, s.seen, s.bets = map[string]*vcard{}, map[string]bool{}, map[string]int64{}
	s.says, s.sayT = map[string]string{}, map[string]float64{}
	s.acked, s.balSeq, s.balD = false, 0, 0
	s.viewT = netNow()
}

func (s *Net) join(a *App, id string) {
	s.sid, s.mode, s.host = id, 2, nil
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
	s.mode, s.host, s.view = 0, nil, nil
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
			if h.playing {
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
		if !p.local && now-p.last > 20 {
			h.remove(p, now)
			s.chatOut(p.name + " lost connection")
		}
	}
	h.step(now)
	a.bal = s.me.chips
	if h.dirty || now-h.lastPub > 2 {
		h.dirty, h.lastPub = false, now
		s.view, s.viewT = h.view(s.me, now), now
		for _, p := range append(append([]*nPlayer{}, h.seats...), h.queue...) {
			if !p.local {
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
		if s.host.playing {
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
		txt("No tables open right now. Host one!", 640, 330, 24, rgba(255, 255, 255, 150), 0)
	}
	for i, inf := range ls {
		if i >= 6 {
			break
		}
		y := 190 + float64(i)*68
		sprite(fmt.Sprint("nrow|", inf.Name, inf.Game, inf.Info, inf.N, inf.Max, inf.Q, inf.Fee), 150, y, 980, 62, func() {
			rrect(0, 0, 980, 58, 12, rgba(0, 0, 0, 110))
			rrectS(0, 0, 980, 58, 12, 1.5, rgba(255, 215, 80, 110))
			otxtRaw(inf.Name+"'s table", 22, 29, 24, cWhite, -1)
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
	txt(label, 470, y+22, 22, rgba(255, 255, 255, 200), 1)
	d := 0
	if a.button("-", 500, y, 46, 44, canDn) {
		d = -1
	}
	sprite(fmt.Sprint("stepv|", val), 556, y, 220, 44, func() {
		rrect(0, 0, 220, 44, 10, rgba(0, 0, 0, 120))
		otxtRaw(val, 110, 22, 22, cGold, 0)
	})
	if a.button("+", 786, y, 46, 44, canUp) {
		d = 1
	}
	return d
}

func (s *Net) frameSetup(a *App) {
	def := netGames[s.gameI]
	otxt("Host a Table", 640, 130, 40, cGold, 0)
	s.gameI = (s.gameI + a.stepper("Game", def.name, 190, len(netGames) > 1, len(netGames) > 1) + len(netGames)) % len(netGames)
	def = netGames[s.gameI]
	s.stI = max(0, min(len(def.stakes)-1, s.stI))
	s.stI += a.stepper(def.word, fmtN(def.stakes[s.stI]), 254, s.stI > 0, s.stI < len(def.stakes)-1)
	s.seats = max(2, min(def.maxP, s.seats))
	s.seats += a.stepper("Seats", fmt.Sprint(s.seats), 318, s.seats > 2, s.seats < def.maxP)
	s.feeI += a.stepper("Entrance fee", fmtN(netFees[s.feeI]), 382, s.feeI > 0, s.feeI < len(netFees)-1)
	txt("The fee is paid to you by everyone who joins. Extra players wait in line and rotate in each round; you always keep your seat.", 640, 462, 17, rgba(255, 255, 255, 170), 0)
	txt("Chips are everyone's own balance. Luck and upgrades don't work at online tables.", 640, 488, 17, rgba(255, 255, 255, 170), 0)
	if a.button("Back", 400, 628, 180, 64, true) {
		s.mode = 0
	}
	if a.button("Open table", 620, 628, 260, 64, s.mq.Up() && a.bal > 0) {
		s.open(a)
	}
}

// seat spots: you at the bottom, the rest clockwise from the lower left
var netSpots = [][2]float64{{640, 500}, {175, 400}, {270, 208}, {1010, 208}, {1105, 400}}
var netOrder = [][]int{nil, {0}, {0, 2}, {0, 2, 3}, {0, 1, 2, 4}, {0, 1, 2, 3, 4}}

func (s *Net) card(a *App, key string, id, skin int, x, y, sc, rot float64, mine bool) {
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
	c.tx, c.ty, c.sc, c.rot = x, y, sc, rot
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
	txt(v.Game+"  ·  "+v.Info, 20, 102, 17, rgba(255, 255, 255, 170), -1)
	if len(v.Queue) > 0 {
		txt("In line: "+strings.Join(v.Queue, ", "), 1260, 102, 17, rgba(255, 255, 255, 170), 1)
	}
	if v.Pot > 0 {
		chipStack(640, 104, 18, v.Pot)
		otxt(fmtN(v.Pot), 640, 156, 46, cWhite, 0)
	}
	for k, id := range v.Board {
		x := 640 + (float64(k)-float64(len(v.Board)-1)/2)*96
		s.card(a, fmt.Sprint("b", v.N, k), id, skinIdx(tbl().house), x, 262, 0.8, 0, false)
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
		for k, id := range st.Cards {
			d := float64(k) - float64(len(st.Cards)-1)/2
			s.card(a, fmt.Sprint("s", v.N, st.Name, k), id, st.Skin, x+d*gap, y-64*sc-8, sc, d*0.15, me)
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
		switch {
		case st.Tag != "":
			pill(st.Tag, x, y-26, 17, rgba(0, 0, 0, 190), cGold)
		case st.Fold:
			pill("Folded", x, y-26, 17, rgba(0, 0, 0, 190), rgb(200, 200, 200))
		case st.Out:
			pill("Next hand", x, y-26, 16, rgba(0, 0, 0, 150), rgb(200, 200, 200))
		case st.Say != "" && a.now-s.sayT[key] < 2.8:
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
	if v.Msg != "" {
		banner(v.Msg, 346, 24, cGold)
		if v.Msg != s.lastMsg && strings.Contains(v.Msg, "wins") {
			sfx("win")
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
		if clock != "" && line != "" {
			line += "  ·  " + clock
		} else if clock != "" {
			line = clock
		}
		txt(line, 640, 598, 19, cGold, 0)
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
	if a.field(&s.chatIn, 20, 674, 388, 28, 90, "Click here to chat, Enter to send") {
		s.sendChat(a)
	}
}
