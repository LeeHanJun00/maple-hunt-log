// 패치: 공개 저장소의 patch/version.json 을 보고 새 app.html 을 미리 받아 둔다.
// 화면에서 업데이트 버튼을 누르면 그때 바꾼다.
// 실행 파일은 건드리지 않는다. 받은 내용은 sha256 이 맞을 때만 쓴다.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

// 이 실행 파일의 버전. 화면이 새 실행 파일을 요구하면(core) 받지 않는다.
const core = 2

// 새 버전을 찾는 두 곳. raw 는 예전 내용을 한동안 줄 수 있어서 api 를 먼저 보고,
// api 가 막히면(IP마다 시간당 60번) raw 로 확인한다. 시험할 때는 -X 로 바꾼다.
var (
	api  = "https://api.github.com/repos/LeeHanJun00/maple-hunt-log/contents/patch"
	base = "https://raw.githubusercontent.com/LeeHanJun00/maple-hunt-log/main/patch"
)

var (
	patched []byte // 받아 둔 화면. 없으면 실행 파일 안의 화면을 쓴다
	pageVer = 0
	next    manifest // 받아 두고 버튼을 기다리는 새 버전
	nextB   []byte
	nextJ   []byte
	verRe   = regexp.MustCompile(`<meta name="app-version" content="(\d+)">`)
)

type manifest struct {
	Version int    `json:"version"`
	Core    int    `json:"core"`
	SHA256  string `json:"sha256"`
	Note    string `json:"note"`
}

func verOf(b []byte) int {
	m := verRe.FindSubmatch(b)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}

func current() []byte {
	mu.Lock()
	defer mu.Unlock()
	if patched != nil {
		return patched
	}
	return page
}

func version() int {
	mu.Lock()
	defer mu.Unlock()
	return pageVer
}

func waiting() int {
	mu.Lock()
	defer mu.Unlock()
	return next.Version
}

// GET: 기다리는 새 버전, POST ?check: 지금 확인, POST: 새 버전으로 바꾸기
func update(w http.ResponseWriter, r *http.Request, dir string) {
	online := true
	if r.Method == "POST" {
		if r.URL.RawQuery == "check" {
			online = checkUpdate()
		} else if !apply(dir) {
			http.Error(w, "write failed", 500)
			return
		}
	}
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"version": next.Version, "note": next.Note, "online": online})
}

func apply(dir string) bool {
	mu.Lock()
	defer mu.Unlock()
	if nextB == nil {
		return true
	}
	if replace(filepath.Join(dir, "patch.html"), nextB) != nil || replace(filepath.Join(dir, "patch.json"), nextJ) != nil {
		return false
	}
	patched, pageVer = nextB, next.Version
	next, nextB, nextJ = manifest{}, nil, nil
	return true
}

func (m manifest) ok(b []byte) bool {
	h := sha256.Sum256(b)
	return m.Core <= core && hex.EncodeToString(h[:]) == m.SHA256 && verOf(b) == m.Version
}

func use(m manifest, b []byte) {
	mu.Lock()
	defer mu.Unlock()
	if m.Version > pageVer {
		patched, pageVer = b, m.Version
	}
}

// 지난번에 받아 둔 화면을 불러온다. 실행 파일 안의 화면이 더 새것이면 쓰지 않는다.
func loadPatch(dir string) {
	mu.Lock()
	pageVer = verOf(page)
	mu.Unlock()
	var m manifest
	j, err := os.ReadFile(filepath.Join(dir, "patch.json"))
	if err != nil || json.Unmarshal(j, &m) != nil {
		return
	}
	if b, err := os.ReadFile(filepath.Join(dir, "patch.html")); err == nil && m.ok(b) {
		use(m, b)
	}
}

func get(url string, limit int64) ([]byte, error) {
	c := http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github.raw+json, */*")
	req.Header.Set("User-Agent", name)
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

// 확인에 성공했으면 true. 새 버전이 없어도 true 다.
func checkUpdate() bool {
	for _, from := range []string{api, base} {
		if from != "" && checkFrom(from) {
			return true
		}
	}
	return false
}

func checkFrom(from string) bool {
	var m manifest
	j, err := get(from+"/version.json", 16<<10)
	if err != nil || json.Unmarshal(j, &m) != nil || m.Version == 0 {
		return false
	}
	if m.Version <= version() || m.Version <= waiting() || m.Core > core {
		return true
	}
	b, err := get(fmt.Sprintf("%s/app-%d.html", from, m.Version), 8<<20)
	if err != nil || !m.ok(b) {
		return false
	}
	mu.Lock()
	next, nextB, nextJ = m, b, j
	mu.Unlock()
	return true
}
