package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const repoRaw = "https://raw.githubusercontent.com/binjin-maker/gamble/main/"

var upd struct {
	sync.Mutex
	status string
	ready  string // path of downloaded new exe
	ver    string
}

func updStatus() (string, bool) {
	upd.Lock()
	defer upd.Unlock()
	return upd.status, upd.ready != ""
}

func setUpd(s string) {
	upd.Lock()
	upd.status = s
	upd.Unlock()
}

func verNewer(remote, local string) bool {
	r, l := strings.Split(strings.TrimSpace(remote), "."), strings.Split(local, ".")
	for i := 0; i < len(r) || i < len(l); i++ {
		var a, b int
		if i < len(r) {
			a, _ = strconv.Atoi(r[i])
		}
		if i < len(l) {
			b, _ = strconv.Atoi(l[i])
		}
		if a != b {
			return a > b
		}
	}
	return false
}

func cleanupOld() {
	if exe, err := os.Executable(); err == nil {
		os.Remove(exe + ".old")
		os.Remove(exe + ".new")
	}
}

var shaRe = regexp.MustCompile(`([0-9a-f]{40}) refs/heads/main`)

// latestRef asks GitHub's git endpoint for main's commit, which is never CDN-cached.
// Falls back to "main" (cached up to ~5 min) if that fails.
func latestRef(cl *http.Client) string {
	resp, err := cl.Get("https://github.com/binjin-maker/gamble.git/info/refs?service=git-upload-pack")
	if err != nil {
		return "main"
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if m := shaRe.FindSubmatch(b); resp.StatusCode == 200 && m != nil {
		return string(m[1])
	}
	return "main"
}

// updAsset is the file in the repo that holds this platform's build ("" = no auto-update).
func updAsset() string {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "windows/amd64":
		return "gamblr.ex_"
	case "darwin/arm64":
		return "gamblr-mac-arm64"
	case "darwin/amd64":
		return "gamblr-mac-intel"
	}
	return ""
}

// checkUpdate polls for a new build the whole time the game is open.
func checkUpdate() {
	if updAsset() == "" {
		return
	}
	setUpd("Checking for updates...")
	last := ""
	for {
		if checkOnce(&last) {
			return
		}
		time.Sleep(30 * time.Second)
	}
}

func checkOnce(last *string) bool {
	cl := &http.Client{Timeout: 15 * time.Second}
	ref := latestRef(cl)
	if ref != "main" && ref == *last {
		return false
	}
	base := "https://raw.githubusercontent.com/binjin-maker/gamble/" + ref + "/"
	resp, err := cl.Get(fmt.Sprintf("%sversion.txt?t=%d", base, time.Now().Unix()))
	if err != nil {
		setUpd("Offline - will retry")
		return false
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64))
	resp.Body.Close()
	remote := strings.TrimSpace(string(b))
	if resp.StatusCode != 200 || !verNewer(remote, Version) {
		if resp.StatusCode == 200 {
			*last = ref
		}
		setUpd("Up to date")
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		setUpd("Update failed")
		return false
	}
	setUpd("Downloading v" + remote + "...")
	dl := &http.Client{Timeout: 10 * time.Minute}
	resp, err = dl.Get(fmt.Sprintf("%s%s?t=%d", base, updAsset(), time.Now().Unix()))
	if err != nil || resp.StatusCode != 200 {
		setUpd("Update download failed - will retry")
		return false
	}
	defer resp.Body.Close()
	tmp := exe + ".new"
	f, err := os.Create(tmp)
	if err != nil {
		setUpd("Update failed (can't write next to the exe)")
		return true
	}
	var got int64
	buf := make([]byte, 256<<10)
	head := []byte{}
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if len(head) < 2 {
				head = append(head, buf[:n]...)
			}
			f.Write(buf[:n])
			got += int64(n)
			if resp.ContentLength > 0 {
				setUpd(fmt.Sprintf("Downloading v%s... %d%%", remote, got*100/resp.ContentLength))
			}
		}
		if rerr != nil {
			break
		}
	}
	f.Close()
	// sanity-check the file type: a Windows exe starts "MZ", a Mac binary 0xCF 0xFA
	m0, m1 := byte('M'), byte('Z')
	if runtime.GOOS == "darwin" {
		m0, m1 = 0xCF, 0xFA
	}
	if got < 1<<20 || len(head) < 2 || head[0] != m0 || head[1] != m1 || (resp.ContentLength > 0 && got != resp.ContentLength) {
		os.Remove(tmp)
		setUpd("Update download failed - will retry")
		return false
	}
	upd.Lock()
	upd.status, upd.ready, upd.ver = "Installing v"+remote+"...", tmp, remote
	upd.Unlock()
	return true
}

// applyUpdate swaps the exe and relaunches. Called from the menu when idle.
func applyUpdate() {
	upd.Lock()
	tmp := upd.ready
	upd.ready = ""
	upd.Unlock()
	exe, err := os.Executable()
	if err != nil || tmp == "" {
		return
	}
	os.Chmod(tmp, 0o755)
	os.Remove(exe + ".old")
	if os.Rename(exe, exe+".old") != nil {
		setUpd("Update failed")
		return
	}
	if os.Rename(tmp, exe) != nil {
		os.Rename(exe+".old", exe)
		setUpd("Update failed")
		return
	}
	if exec.Command(exe).Start() == nil {
		os.Exit(0)
	}
}
