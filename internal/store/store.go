package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct { DB *sql.DB }
func Open(path string)(*Store,error){
	db,err:=sql.Open("sqlite",path);if err!=nil{return nil,err}
	db.SetMaxOpenConns(1)
	queries:=[]string{
		"PRAGMA journal_mode=WAL","PRAGMA foreign_keys=ON",
		`CREATE TABLE IF NOT EXISTS workers(id TEXT PRIMARY KEY,name TEXT NOT NULL,hostname TEXT NOT NULL,cpu_cores INTEGER NOT NULL,slots INTEGER NOT NULL,last_heartbeat INTEGER NOT NULL,created_at INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS jobs(id TEXT PRIMARY KEY,type TEXT NOT NULL,status TEXT NOT NULL,total_tasks INTEGER NOT NULL,created_at INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS tasks(id TEXT PRIMARY KEY,job_id TEXT NOT NULL REFERENCES jobs(id),type TEXT NOT NULL,payload TEXT NOT NULL,status TEXT NOT NULL,worker_id TEXT,attempt INTEGER NOT NULL DEFAULT 0,max_attempts INTEGER NOT NULL,fencing_token INTEGER NOT NULL DEFAULT 0,lease_expires_at INTEGER,result TEXT,last_error TEXT,created_at INTEGER NOT NULL,updated_at INTEGER NOT NULL)`,
		"CREATE INDEX IF NOT EXISTS idx_tasks_claim ON tasks(status,created_at)",
		"CREATE INDEX IF NOT EXISTS idx_tasks_job ON tasks(job_id)",
		"CREATE INDEX IF NOT EXISTS idx_tasks_worker ON tasks(worker_id)",
	}
	for _,q:=range queries{if _,err=db.Exec(q);err!=nil{db.Close();return nil,fmt.Errorf("schema: %w",err)}}
	return &Store{DB:db},nil
}
func(s *Store)Close()error{return s.DB.Close()}
func Now()int64{return time.Now().UnixNano()}
