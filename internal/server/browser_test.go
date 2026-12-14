package server

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// Set TCB_BROWSER to a Chromium-based browser to run the full client on loopback.
func TestBrowserImport(t *testing.T) {
	browser := os.Getenv("TCB_BROWSER")
	if browser == "" {
		t.Skip("set TCB_BROWSER to run browser checks")
	}
	fixture := `<table><tr><td>节次</td><td>星期一</td><td>星期二</td><td>星期三</td><td>星期四</td><td>星期五</td></tr>
 <tr><td>12节</td><td rowspan="2">高等数学01020304<br>李华<br>1-16周<br>2-607</td><td></td><td></td><td></td><td></td></tr>
 <tr><td>34节</td><td></td><td></td><td></td><td></td></tr></table>`
	legacy, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte(strings.ReplaceAll(fixture, "高等数学", "大学物理")))
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan string, 1)
	app := New().Handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Log(r.Method, r.RequestURI)
		if r.Method != "GET" || r.ContentLength != 0 || (r.URL.RawQuery != "" && r.RequestURI != "/app.js?v=local-wasm-1") {
			t.Errorf("unexpected request %s", r.RequestURI)
		}
		switch r.URL.Path {
		case "/test":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<iframe src="/"></iframe><script>
 const frame=document.querySelector('iframe')
 let offline=false
 const delay=()=>new Promise(r=>setTimeout(r,60))
 frame.onload=async()=>{
 const get=id=>frame.contentDocument.getElementById(id)
 try {
 while(!offline && get('empty-state').classList.contains('hidden')) await delay()
 if(offline){
 const w=frame.contentWindow
 const fetchOriginal=w.fetch.bind(w)
 w.fetch=(url,...args)=>url==='./parser.wasm'?Promise.reject(Error('offline')):fetchOriginal(url,...args)
 get('btn-open-import').click()
 get('html-textarea').value='offline-fixture'
 get('btn-parse-html').click()
 await delay()
 if(!get('import-feedback').textContent.includes('课表未上传'))throw Error('offline')
 await fetch('/pass')
 return
 }
 get('btn-open-import').click()
 get('html-textarea').value=%q
 get('btn-parse-html').click()
 async function check(name){
 for(let i=0;i<160;i++){
 if(get('preview-list').textContent.includes(name))return
 if(!get('import-feedback').classList.contains('hidden'))throw Error('feedback')
 await delay()
 }
 throw Error('timeout')
 }
 await check('高等数学')
 get('btn-preview-back').click()
 const files=new DataTransfer()
 files.items.add(new File([Uint8Array.from(atob('%s'),c=>c.charCodeAt(0))],'private.html'))
 get('html-file-input').files=files.files
 get('html-file-input').dispatchEvent(new Event('change'))
 await check('大学物理')
 get('btn-preview-commit').click()
 const c=JSON.parse(localStorage.getItem('tcb_timetable_v1')).courses[0]
 if(c.name!=='大学物理'||c.slots[0].end!==4)throw Error('storage')
 offline=true
 frame.contentWindow.location.reload()
 } catch(e){await fetch('/fail/'+(['feedback','storage','timeout'].includes(e.message)?e.message:e.name))}
 }
 </script>`, fixture, base64.StdEncoding.EncodeToString(legacy))
		case "/", "/style.css", "/app.js", "/api/timetable", "/parser.wasm", "/parser-worker.js", "/wasm_exec.js", "/favicon.ico":
			app.ServeHTTP(w, r)
		default:
			select {
			case result <- r.URL.Path:
			default:
			}
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, browser, "--headless=new", "--disable-gpu", "--no-first-run", "--disable-background-networking", "--user-data-dir="+t.TempDir(), srv.URL+"/test")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); cmd.Wait(); time.Sleep(500 * time.Millisecond) }()
	select {
	case path := <-result:
		if path != "/pass" {
			t.Fatal(path)
		}
	case <-ctx.Done():
		t.Fatal("browser timeout")
	}
}
