// A throwaway local MQTT broker (QoS 0, retained messages, wills) for testing online tables:
//
//	go run ./tools/broker        then start Gamblr with GAMBLR_BROKER=tcp://127.0.0.1:18830
package main

import (
	"bufio"
	"io"
	"log"
	"net"
	"strings"
	"sync"
)

type client struct {
	conn  net.Conn
	subs  []string
	willT string
	mu    sync.Mutex
}

var (
	mu       sync.Mutex
	clients  = map[*client]bool{}
	retained = map[string][]byte{}
)

func match(f, t string) bool {
	fs, ts := strings.Split(f, "/"), strings.Split(t, "/")
	for i, p := range fs {
		if p == "#" {
			return true
		}
		if i >= len(ts) || (p != "+" && p != ts[i]) {
			return false
		}
	}
	return len(fs) == len(ts)
}

func packet(head byte, body []byte) []byte {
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

func str(s string) []byte { return append([]byte{byte(len(s) >> 8), byte(len(s))}, s...) }

func publish(topic string, data []byte, retain bool) {
	mu.Lock()
	if retain {
		if len(data) == 0 {
			delete(retained, topic)
		} else {
			retained[topic] = data
		}
	}
	var to []*client
	for c := range clients {
		for _, f := range c.subs {
			if match(f, topic) {
				to = append(to, c)
				break
			}
		}
	}
	mu.Unlock()
	p := packet(0x30, append(str(topic), data...))
	for _, c := range to {
		c.mu.Lock()
		c.conn.Write(p)
		c.mu.Unlock()
	}
}

func serve(conn net.Conn) {
	c := &client{conn: conn}
	br := bufio.NewReader(conn)
	clean := false
	defer func() {
		mu.Lock()
		delete(clients, c)
		mu.Unlock()
		conn.Close()
		if !clean && c.willT != "" {
			publish(c.willT, nil, true)
		}
	}()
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
		body := make([]byte, n)
		if _, err := io.ReadFull(br, body); err != nil {
			return
		}
		rd := func(pos int) (string, int) {
			l := int(body[pos])<<8 | int(body[pos+1])
			return string(body[pos+2 : pos+2+l]), pos + 2 + l
		}
		switch h >> 4 {
		case 1:
			flags := body[7]
			_, pos := rd(10)
			if flags&4 != 0 {
				c.willT, _ = rd(pos)
			}
			mu.Lock()
			clients[c] = true
			mu.Unlock()
			conn.Write([]byte{0x20, 2, 0, 0})
		case 8:
			f, _ := rd(2)
			mu.Lock()
			c.subs = append(c.subs, f)
			var keep [][2]string
			for t, d := range retained {
				if match(f, t) {
					keep = append(keep, [2]string{t, string(d)})
				}
			}
			mu.Unlock()
			c.mu.Lock()
			conn.Write([]byte{0x90, 3, body[0], body[1], 0})
			for _, k := range keep {
				conn.Write(packet(0x31, append(str(k[0]), k[1]...)))
			}
			c.mu.Unlock()
		case 3:
			t, pos := rd(0)
			publish(t, body[pos:], h&1 != 0)
		case 12:
			c.mu.Lock()
			conn.Write([]byte{0xD0, 0})
			c.mu.Unlock()
		case 14:
			clean = true
			return
		}
	}
}

func main() {
	l, err := net.Listen("tcp", "127.0.0.1:18830")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("test broker on 127.0.0.1:18830")
	for {
		conn, err := l.Accept()
		if err != nil {
			continue
		}
		go serve(conn)
	}
}
