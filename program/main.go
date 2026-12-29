// 메이플 사냥 일지: 이 PC 안에서만 도는 작은 서버를 켜고 앱 창을 연다.
// 기록은 사용자 설정 폴더의 MapleHuntLog/records.json 에 저장한다.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sync"
	"time"
)

//go:embed app.html
var page []byte

// 랭킹 초대 주소. 공개 저장소에는 올리지 않고 나눠 줄 파일을 만들 때만 넣는다.
//
//go:embed invite.txt
var invite []byte

const name = "maple-hunt-log"

var (
	mu    sync.Mutex
	file  string
	idRe  = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	conns int
	since = time.Now().Add(60 * time.Second)
)

func load() (map[string]json.RawMessage, error) {
	m := map[string]json.RawMessage{}
	b, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return m, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &m)
	}
	return m, err
}

// 저장 중 꺼져도 기존 기록이 깨지지 않게 임시 파일에 쓴 뒤 바꾼다.
func save(m map[string]json.RawMessage) error {
	b, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return err
	}
	return replace(file, b)
}

func replace(file string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(file), "records-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}

func records(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	m, err := load()
	if err != nil {
		http.Error(w, "read failed", 500)
		return
	}
	switch r.Method {
	case "GET":
	case "POST": // {id: 기록} 추가·수정, null 이면 삭제
		in := map[string]json.RawMessage{}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<20)).Decode(&in) != nil {
			http.Error(w, "bad json", 400)
			return
		}
		for id, v := range in {
			if !idRe.MatchString(id) {
				http.Error(w, "bad id", 400)
				return
			}
			if string(v) == "null" {
				delete(m, id)
			} else {
				m[id] = v
			}
		}
		if save(m) != nil {
			http.Error(w, "write failed", 500)
			return
		}
	default:
		http.Error(w, "method", 405)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

// 랭킹 참가 정보(초대 주소, 닉네임, 내 열쇠)를 ranking.json 에 둔다.
func config(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	path := filepath.Join(filepath.Dir(file), "ranking.json")
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case "GET":
		b, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			b = []byte("null")
		} else if err != nil {
			http.Error(w, "read failed", 500)
			return
		}
		w.Write(b)
	case "POST":
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<10))
		if err != nil || !json.Valid(b) {
			http.Error(w, "bad json", 400)
			return
		}
		if replace(path, b) != nil {
			http.Error(w, "write failed", 500)
			return
		}
		w.Write(b)
	default:
		http.Error(w, "method", 405)
	}
}

// 창이 열려 있는 동안 유지되는 연결. 모두 끊기면 프로그램을 끝낸다.
func alive(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	conns++
	mu.Unlock()
	w.Header().Set("Content-Type", "text/event-stream")
	fmt.Fprint(w, ": ok\n\n")
	w.(http.Flusher).Flush()
	seen := 0
	for t := time.NewTicker(2 * time.Second); ; {
		select {
		case <-r.Context().Done():
			t.Stop()
		case <-t.C:
			if v := waiting(); v != seen {
				seen = v
				fmt.Fprintf(w, "event: update\ndata: %d\n\n", v)
				w.(http.Flusher).Flush()
			}
			continue
		}
		break
	}
	mu.Lock()
	conns--
	since = time.Now().Add(5 * time.Second)
	mu.Unlock()
}

func open(url string) {
	if runtime.GOOS != "windows" {
		fmt.Println(url)
		return
	}
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		for _, p := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			exe := filepath.Join(os.Getenv(env), p)
			if _, err := os.Stat(exe); os.Getenv(env) != "" && err == nil && exec.Command(exe, "--app="+url, "--window-size=1180,940").Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func main() {
	dir, err := os.UserConfigDir()
	if err != nil {
		os.Exit(1)
	}
	dir = filepath.Join(dir, "MapleHuntLog")
	if os.MkdirAll(dir, 0o700) != nil {
		os.Exit(1)
	}
	file = filepath.Join(dir, "records.json")

	var ln net.Listener
	var host string
	for port := 47831; port < 47841; port++ {
		host = fmt.Sprintf("127.0.0.1:%d", port)
		if ln, err = net.Listen("tcp", host); err == nil {
			break
		}
		c := http.Client{Timeout: time.Second}
		if res, e := c.Get("http://" + host + "/ping"); e == nil {
			b, _ := io.ReadAll(io.LimitReader(res.Body, 64))
			res.Body.Close()
			if string(b) == name { // 이미 켜져 있으면 창만 하나 더 연다
				open("http://" + host + "/")
				return
			}
		}
	}
	if ln == nil {
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, name) })
	mux.HandleFunc("/records", records)
	mux.HandleFunc("/config", config)
	mux.HandleFunc("/invite", func(w http.ResponseWriter, r *http.Request) { w.Write(bytes.TrimSpace(invite)) })
	mux.HandleFunc("/update", func(w http.ResponseWriter, r *http.Request) { update(w, r, dir) })
	mux.HandleFunc("/alive", alive)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(current())
	})
	// 다른 웹사이트가 이 서버에 접근하지 못하게 주소와 출처를 확인한다.
	guard := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o := r.Header.Get("Origin")
		if r.Host != host || (o != "" && o != "http://"+host) || (r.Method == "POST" && o == "") {
			http.Error(w, "forbidden", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})
	go http.Serve(ln, guard)
	loadPatch(dir)
	go func() {
		for {
			checkUpdate()
			time.Sleep(30 * time.Minute)
		}
	}()
	open("http://" + host + "/")
	for {
		time.Sleep(time.Second)
		mu.Lock()
		done := conns == 0 && time.Now().After(since)
		mu.Unlock()
		if done {
			return
		}
	}
}
