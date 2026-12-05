package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// Discord Rich Presence: tells the Discord desktop app (if it's running) what you're playing.
// It talks to Discord's local pipe only; nothing goes over the network from here.

const discordAppID = "1578590851335065631"

var presence struct {
	sync.Mutex
	details, state string
}

func setPresence(details, state string) {
	presence.Lock()
	presence.details, presence.state = details, state
	presence.Unlock()
}

func discordFrame(w io.Writer, op uint32, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	buf := make([]byte, 8+len(b))
	binary.LittleEndian.PutUint32(buf, op)
	binary.LittleEndian.PutUint32(buf[4:], uint32(len(b)))
	copy(buf[8:], b)
	_, err = w.Write(buf)
	return err
}

func discordRead(r io.Reader) error {
	h := make([]byte, 8)
	if _, err := io.ReadFull(r, h); err != nil {
		return err
	}
	n := binary.LittleEndian.Uint32(h[4:])
	if n > 1<<20 {
		return fmt.Errorf("frame too big")
	}
	_, err := io.CopyN(io.Discard, r, int64(n))
	return err
}

// discordDial opens Discord's local IPC: a named pipe on Windows, a socket file on a Mac.
func discordDial(i int) (io.ReadWriteCloser, error) {
	if runtime.GOOS == "windows" {
		return os.OpenFile(fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i), os.O_RDWR, 0)
	}
	dir := os.Getenv("TMPDIR")
	if dir == "" {
		dir = "/tmp"
	}
	return net.DialTimeout("unix", filepath.Join(dir, fmt.Sprintf("discord-ipc-%d", i)), 2*time.Second)
}

func discordConnect() io.ReadWriteCloser {
	for i := 0; i < 10; i++ {
		f, err := discordDial(i)
		if err != nil {
			continue
		}
		if discordFrame(f, 0, map[string]any{"v": 1, "client_id": discordAppID}) == nil && discordRead(f) == nil {
			return f
		}
		f.Close()
	}
	return nil
}

func discordLoop() {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		return
	}
	start := time.Now().Unix()
	var f io.ReadWriteCloser
	lastD, lastS := "", ""
	for {
		if f == nil {
			if f = discordConnect(); f == nil {
				time.Sleep(20 * time.Second)
				continue
			}
			lastD, lastS = "", ""
		}
		presence.Lock()
		d, s := presence.details, presence.state
		presence.Unlock()
		if d != "" && (d != lastD || s != lastS) {
			err := discordFrame(f, 1, map[string]any{
				"cmd":   "SET_ACTIVITY",
				"nonce": fmt.Sprintf("%016x", rand.Int63()),
				"args": map[string]any{
					"pid": os.Getpid(),
					"activity": map[string]any{
						"details":    d,
						"state":      s,
						"timestamps": map[string]any{"start": start},
					},
				},
			})
			if err == nil {
				err = discordRead(f)
			}
			if err != nil {
				f.Close()
				f = nil
				continue
			}
			lastD, lastS = d, s
		}
		time.Sleep(5 * time.Second)
	}
}
