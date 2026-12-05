package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"math/rand"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// A tiny MQTT 3.1.1 client (QoS 0 only). Online tables talk through a free public
// message relay, so nobody has to open ports or run a server.

var mqBrokers = []string{"tls://broker.emqx.io:8883", "tls://broker.hivemq.com:8883"}

type mqMsg struct {
	topic string
	data  []byte
}

type mqClient struct {
	mu    sync.Mutex
	subs  []string
	out   chan []byte
	In    chan mqMsg
	up    bool
	dead  bool
	conn  net.Conn
	willT string
}

func mqStr(s string) []byte { return append([]byte{byte(len(s) >> 8), byte(len(s))}, s...) }

func mqPacket(head byte, body []byte) []byte {
	p := []byte{head}
	n := len(body)
	for {
		b := byte(n % 128)
		n /= 128
		if n > 0 {
			b |= 128
		}
		p = append(p, b)
		if n == 0 {
			break
		}
	}
	return append(p, body...)
}

// mqDial connects in the background and keeps reconnecting. willT, if set, is a retained
// topic the relay clears for us if we vanish.
func mqDial(willT string) *mqClient {
	c := &mqClient{out: make(chan []byte, 256), In: make(chan mqMsg, 512), willT: willT}
	go c.run()
	return c
}

func (c *mqClient) Up() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.up
}

func (c *mqClient) connect() net.Conn {
	list := mqBrokers
	if b := os.Getenv("GAMBLR_BROKER"); b != "" {
		list = []string{b}
	}
	for _, b := range list {
		secure := strings.HasPrefix(b, "tls://")
		addr := b[strings.Index(b, "://")+3:]
		conn, err := net.DialTimeout("tcp", addr, 6*time.Second)
		if err != nil {
			continue
		}
		if secure {
			host, _, _ := net.SplitHostPort(addr)
			tc := tls.Client(conn, &tls.Config{ServerName: host})
			conn.SetDeadline(time.Now().Add(8 * time.Second))
			if tc.Handshake() != nil {
				conn.Close()
				continue
			}
			conn = tc
		}
		flags := byte(0x02)
		body := append(mqStr("MQTT"), 4, 0, 0, 60)
		body = append(body, mqStr(fmt.Sprintf("gamblr-%08x%04x", rand.Uint32(), rand.Intn(65536)))...)
		if c.willT != "" {
			flags |= 0x04 | 0x20
			body = append(body, mqStr(c.willT)...)
			body = append(body, 0, 0)
		}
		body[7] = flags
		conn.SetDeadline(time.Now().Add(8 * time.Second))
		ack := make([]byte, 4)
		if _, err := conn.Write(mqPacket(0x10, body)); err != nil {
			conn.Close()
			continue
		}
		if _, err := io.ReadFull(conn, ack); err != nil || ack[0] != 0x20 || ack[3] != 0 {
			conn.Close()
			continue
		}
		conn.SetDeadline(time.Time{})
		return conn
	}
	return nil
}

func mqSub(topic string) []byte {
	return mqPacket(0x82, append(append([]byte{0, 1}, mqStr(topic)...), 0))
}

func (c *mqClient) run() {
	for {
		c.mu.Lock()
		dead := c.dead
		c.mu.Unlock()
		if dead {
			return
		}
		conn := c.connect()
		if conn == nil {
			time.Sleep(3 * time.Second)
			continue
		}
		c.mu.Lock()
		if c.dead {
			c.mu.Unlock()
			conn.Close()
			return
		}
		c.conn, c.up = conn, true
		subs := append([]string{}, c.subs...)
		c.mu.Unlock()
		for _, s := range subs {
			conn.Write(mqSub(s))
		}
		done := make(chan struct{})
		go func() {
			ping := time.NewTicker(20 * time.Second)
			defer ping.Stop()
			for {
				select {
				case p := <-c.out:
					if p == nil {
						conn.Close()
						return
					}
					if _, err := conn.Write(p); err != nil {
						conn.Close()
						return
					}
				case <-ping.C:
					conn.Write([]byte{0xC0, 0})
				case <-done:
					return
				}
			}
		}()
		c.read(conn)
		close(done)
		conn.Close()
		c.mu.Lock()
		c.up = false
		c.mu.Unlock()
	}
}

func (c *mqClient) read(conn net.Conn) {
	br := bufio.NewReader(conn)
	for {
		h, err := br.ReadByte()
		if err != nil {
			return
		}
		n, shift := 0, 0
		for {
			b, err := br.ReadByte()
			if err != nil {
				return
			}
			n |= int(b&127) << shift
			shift += 7
			if b&128 == 0 {
				break
			}
		}
		if n > 1<<20 {
			return
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(br, body); err != nil {
			return
		}
		if h>>4 != 3 || n < 2 {
			continue
		}
		tl := int(body[0])<<8 | int(body[1])
		if 2+tl > n {
			continue
		}
		pos := 2 + tl
		if h&0x06 != 0 { // QoS > 0 carries a packet id
			pos += 2
		}
		if pos > n {
			continue
		}
		select {
		case c.In <- mqMsg{string(body[2 : 2+tl]), body[pos:]}:
		default:
		}
	}
}

func (c *mqClient) send(p []byte) {
	select {
	case c.out <- p:
	default:
	}
}

func (c *mqClient) Sub(topic string) {
	c.mu.Lock()
	c.subs = append(c.subs, topic)
	up := c.up
	c.mu.Unlock()
	if up {
		c.send(mqSub(topic))
	}
}

func (c *mqClient) Pub(topic string, data []byte, retain bool) {
	if !c.Up() {
		return
	}
	h := byte(0x30)
	if retain {
		h |= 1
	}
	c.send(mqPacket(h, append(mqStr(topic), data...)))
}

// Close drops the connection once anything already queued has gone out.
func (c *mqClient) Close() {
	c.mu.Lock()
	c.dead = true
	up := c.up
	c.mu.Unlock()
	if up {
		c.out <- nil
	}
}
