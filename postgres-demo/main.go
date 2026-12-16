// Database-backed acceptance fixture for Hairylime Cloud 2.0.
// CLOUD2-28: second automatic source deployment acceptance; no database changes.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	if os.Getenv("PGHOST") != "/run/postgres" {
		log.Fatal("Select a managed PostgreSQL database")
	}
	db, err := sql.Open("postgres", "connect_timeout=3")
	if err != nil { log.Fatalf("Database configuration unavailable: %v",err) }
	defer db.Close()
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	if _,err=db.Exec("CREATE TABLE IF NOT EXISTS demo_counter (id integer PRIMARY KEY CHECK(id=1), visits bigint NOT NULL); INSERT INTO demo_counter VALUES (1,0) ON CONFLICT (id) DO NOTHING");err!=nil{log.Fatalf("Database initialisation failed: %v",err)}
	mux:=http.NewServeMux()
	mux.HandleFunc("GET /healthz",func(w http.ResponseWriter,r *http.Request){if db.PingContext(r.Context())!=nil{http.Error(w,"Database unavailable",503);return};fmt.Fprint(w,"ok")})
	mux.HandleFunc("GET /api/status",func(w http.ResponseWriter,r *http.Request){var visits int64;if db.QueryRowContext(r.Context(),"SELECT visits FROM demo_counter WHERE id=1").Scan(&visits)!=nil{http.Error(w,"Database unavailable",503);return};w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");_ = json.NewEncoder(w).Encode(map[string]any{"database":"PostgreSQL","visits":visits})})
	mux.HandleFunc("POST /visit",func(w http.ResponseWriter,r *http.Request){if _,err:=db.ExecContext(r.Context(),"UPDATE demo_counter SET visits=visits+1 WHERE id=1");err!=nil{http.Error(w,"Database unavailable",503);return};http.Redirect(w,r,"/",303)})
	mux.HandleFunc("GET /{$}",func(w http.ResponseWriter,r *http.Request){var visits int64;if db.QueryRowContext(r.Context(),"SELECT visits FROM demo_counter WHERE id=1").Scan(&visits)!=nil{http.Error(w,"Database unavailable",503);return};w.Header().Set("Content-Type","text/html; charset=utf-8");w.Header().Set("Cache-Control","no-store");fmt.Fprintf(w,`<!doctype html><html lang="en-AU"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>PostgreSQL demo</title><style>body{font:17px system-ui;background:#f1f6f1;color:#163c30;padding:24px}main{max-width:640px;margin:40px auto;background:white;padding:32px;border-radius:18px}button{background:#25634c;color:white;border:0;border-radius:8px;padding:12px 20px;font:inherit}</style><main><small>HAIRYLIME / CLOUD 2.0</small><h1>PostgreSQL persistence demo</h1><p>This counter is stored in an independent managed database.</p><p>Persistent counter: %d</p><form method="post" action="/visit"><button>Increment counter</button></form><p><a href="/api/status">Live JSON API</a></p><p>Restart or redeploy the application: the count should be retained.</p></main></html>`,visits)})
	log.Fatal((&http.Server{Addr:"127.0.0.1:"+os.Getenv("PORT"),Handler:mux,ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:10*time.Second}).ListenAndServe())
}
