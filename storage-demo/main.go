package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	dir := os.Getenv("APP_STORAGE_PATH")
	if dir == "" {log.Fatal("Select application storage")}
	path := filepath.Join(dir, "counter.txt")
	var mu sync.Mutex
	read := func() (int64,error) {
		b,e:=os.ReadFile(path)
		if os.IsNotExist(e){return 0,nil}
		if e!=nil{return 0,e}
		return strconv.ParseInt(strings.TrimSpace(string(b)),10,64)
	}
	write := func(n int64) error {
		f,e:=os.CreateTemp(dir,".counter-");if e!=nil{return e}
		defer os.Remove(f.Name())
		if _,e=fmt.Fprintln(f,n);e!=nil{f.Close();return e}
		if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
		if e=os.Rename(f.Name(),path);e!=nil{return e}
		d,e:=os.Open(dir);if e!=nil{return e};defer d.Close();return d.Sync()
	}
	mux:=http.NewServeMux()
	mux.HandleFunc("GET /healthz",func(w http.ResponseWriter,r *http.Request){mu.Lock();defer mu.Unlock();if _,e:=read();e!=nil{http.Error(w,"Storage unavailable",503);return};fmt.Fprint(w,"ok")})
	mux.HandleFunc("GET /api/status",func(w http.ResponseWriter,r *http.Request){mu.Lock();defer mu.Unlock();n,e:=read();if e!=nil{http.Error(w,"Storage unavailable",503);return};w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");_ = json.NewEncoder(w).Encode(map[string]any{"storage":"filesystem","visits":n})})
	mux.HandleFunc("POST /visit",func(w http.ResponseWriter,r *http.Request){mu.Lock();defer mu.Unlock();n,e:=read();if e!=nil||write(n+1)!=nil{http.Error(w,"Storage unavailable",503);return};http.Redirect(w,r,"/",303)})
	mux.HandleFunc("GET /{$}",func(w http.ResponseWriter,r *http.Request){mu.Lock();defer mu.Unlock();n,e:=read();if e!=nil{http.Error(w,"Storage unavailable",503);return};w.Header().Set("Content-Type","text/html; charset=utf-8");w.Header().Set("Cache-Control","no-store");fmt.Fprintf(w,`<!doctype html><html lang="en-AU"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Persistent storage demo</title><style>body{font:17px system-ui;background:#f1f6f1;color:#163c30;padding:24px}main{max-width:640px;margin:40px auto;background:white;padding:32px;border-radius:18px}button{background:#25634c;color:white;border:0;border-radius:8px;padding:12px 20px;font:inherit}</style><main><small>HAIRYLIME / CLOUD 2.0</small><h1>Persistent filesystem demo</h1><p>This counter is stored in an independent application volume.</p><p>Persistent counter: %d</p><form method="post" action="/visit"><button>Increment counter</button></form><p><a href="/api/status">Live JSON API</a></p><p>Restart or redeploy the application: the count should be retained.</p></main></html>`,n)})
	log.Fatal((&http.Server{Addr:"127.0.0.1:"+os.Getenv("PORT"),Handler:mux,ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:10*time.Second}).ListenAndServe())
}
