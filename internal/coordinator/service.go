package coordinator

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/YujiItad0ri100/Nebula/internal/api"
	"github.com/YujiItad0ri100/Nebula/internal/store"
)

type Config struct { LeaseDuration time.Duration; MaxAttempts int }
type Service struct { db *sql.DB; cfg Config }
func New(s *store.Store,cfg Config)*Service{if cfg.LeaseDuration<=0{cfg.LeaseDuration=30*time.Second};if cfg.MaxAttempts<=0{cfg.MaxAttempts=3};return &Service{db:s.DB,cfg:cfg}}
func(s *Service)Handler()http.Handler{
	m:=http.NewServeMux()
	m.HandleFunc("GET /{$}",s.index)
	m.HandleFunc("GET /healthz",s.health);m.HandleFunc("GET /metrics",s.metrics)
	m.HandleFunc("POST /v1/workers/register",s.register);m.HandleFunc("POST /v1/workers/heartbeat",s.heartbeat);m.HandleFunc("GET /v1/workers",s.workers)
	m.HandleFunc("POST /v1/jobs",s.submit);m.HandleFunc("GET /v1/jobs",s.jobs);m.HandleFunc("GET /v1/jobs/{id}",s.job)
	m.HandleFunc("POST /v1/tasks/claim",s.claim);m.HandleFunc("POST /v1/tasks/{id}/renew",s.renew);m.HandleFunc("POST /v1/tasks/{id}/result",s.result);m.HandleFunc("POST /v1/tasks/{id}/fail",s.fail)
	return cors(m)
}
func cors(next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Access-Control-Allow-Origin","*");w.Header().Set("Access-Control-Allow-Headers","Content-Type");w.Header().Set("Access-Control-Allow-Methods","GET,POST,OPTIONS");if r.Method=="OPTIONS"{w.WriteHeader(204);return};next.ServeHTTP(w,r)})}
func decode(r *http.Request,v any)error{d:=json.NewDecoder(http.MaxBytesReader(nil,r.Body,1<<20));d.DisallowUnknownFields();return d.Decode(v)}
func write(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
func bad(w http.ResponseWriter,msg string){write(w,400,map[string]string{"error":msg})}
func internal(w http.ResponseWriter,err error){log.Printf("internal error: %v",err);write(w,500,map[string]string{"error":"internal server error"})}
func id()string{const chars="abcdefghijklmnopqrstuvwxyz0123456789";b:=make([]byte,20);for i:=range b{b[i]=chars[rand.Intn(len(chars))]};return string(b)}
func(s *Service)index(w http.ResponseWriter,r *http.Request){
	if err:=s.db.Ping(); err!=nil { http.Error(w,"Nebula coordinator is unavailable",http.StatusServiceUnavailable); return }
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_,_ = fmt.Fprint(w, `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Nebula Coordinator</title>
<style>
:root{color-scheme:dark;font-family:Inter,ui-sans-serif,system-ui,sans-serif;background:#080d18;color:#e7edf7}
body{margin:0;min-height:100vh;display:grid;place-items:center;background:radial-gradient(ellipse at 15% 5%,#172c4b 0,transparent 42%),#080d18}
main{width:min(720px,calc(100% - 40px));padding:36px;border:1px solid #25334a;border-radius:22px;background:#101a2a;box-shadow:0 24px 80px #0007}
.eyebrow{color:#7dd3fc;font-size:12px;letter-spacing:.16em;text-transform:uppercase}
h1{font-size:clamp(32px,6vw,48px);margin:12px 0}
p{color:#aebbd0;line-height:1.65}
.status{display:inline-flex;align-items:center;gap:9px;padding:8px 12px;border:1px solid #235c4b;border-radius:999px;color:#86efac;background:#0c2b25;font-size:13px}
.dot{width:8px;height:8px;border-radius:50%;background:#4ade80}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:12px;margin-top:28px}
a{display:block;padding:16px;border:1px solid #2a3b55;border-radius:12px;color:#dbeafe;text-decoration:none;background:#142238}
a:hover{border-color:#60a5fa;background:#192c46}
small{display:block;color:#94a3b8;margin-top:7px}
footer{margin-top:28px;color:#718096;font-size:12px}
</style>
</head>
<body><main>
<div class="eyebrow">Distributed compute runtime</div>
<h1>Nebula Coordinator</h1>
<div class="status"><span class="dot"></span> Coordinator and database reachable</div>
<p>Nebula coordinates workers and schedules distributed compute tasks. This endpoint confirms that the coordinator is running; it is not the web dashboard.</p>
<div class="grid">
<a href="/healthz">Health check<small>GET /healthz</small></a>
<a href="/metrics">Metrics<small>Prometheus format</small></a>
<a href="/v1/workers">Workers API<small>GET /v1/workers</small></a>
<a href="/v1/jobs">Jobs API<small>GET /v1/jobs</small></a>
</div>
<footer>Nebula · Coordinator service</footer>
</main></body></html>`)
}
func(s *Service)health(w http.ResponseWriter,r *http.Request){if err:=s.db.Ping();err!=nil{internal(w,err);return};write(w,200,map[string]any{"status":"ok","service":"nebula-coordinator"})}
func(s *Service)metrics(w http.ResponseWriter,r *http.Request){var workers,queued,running,done,failed int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM workers WHERE last_heartbeat > ?",time.Now().Add(-10*time.Second).UnixNano()).Scan(&workers)
	_ = s.db.QueryRow("SELECT COUNT(*) FROM tasks WHERE status='queued'").Scan(&queued);_ = s.db.QueryRow("SELECT COUNT(*) FROM tasks WHERE status='running'").Scan(&running);_ = s.db.QueryRow("SELECT COUNT(*) FROM tasks WHERE status='completed'").Scan(&done);_ = s.db.QueryRow("SELECT COUNT(*) FROM tasks WHERE status='failed'").Scan(&failed)
	w.Header().Set("Content-Type","text/plain; version=0.0.4");fmt.Fprintf(w,"nebula_workers_online %d\nnebula_tasks_queued %d\nnebula_tasks_running %d\nnebula_tasks_completed %d\nnebula_tasks_failed %d\n",workers,queued,running,done,failed)}
func(s *Service)register(w http.ResponseWriter,r *http.Request){var q api.RegisterWorkerRequest;if decode(r,&q)!=nil||strings.TrimSpace(q.Name)==""||q.Slots<1||q.CPUCores<1{bad(w,"name, cpu_cores and positive slots are required");return};worker:=id();now:=store.Now()
	_,err:=s.db.Exec("INSERT INTO workers(id,name,hostname,cpu_cores,slots,last_heartbeat,created_at) VALUES(?,?,?,?,?,?,?)",worker,q.Name,q.Hostname,q.CPUCores,q.Slots,now,now);if err!=nil{internal(w,err);return};write(w,201,api.RegisterWorkerResponse{WorkerID:worker})}
func(s *Service)heartbeat(w http.ResponseWriter,r *http.Request){var q api.HeartbeatRequest;if decode(r,&q)!=nil||q.WorkerID==""{bad(w,"worker_id is required");return};res,err:=s.db.Exec("UPDATE workers SET last_heartbeat=?,slots=? WHERE id=?",store.Now(),max(1,q.Slots),q.WorkerID);if err!=nil{internal(w,err);return};n,_:=res.RowsAffected();if n==0{write(w,404,map[string]string{"error":"unknown worker"});return};write(w,200,map[string]bool{"ok":true})}
func(s *Service)workers(w http.ResponseWriter,r *http.Request){rows,err:=s.db.Query("SELECT id,name,hostname,cpu_cores,slots,last_heartbeat FROM workers ORDER BY created_at");if err!=nil{internal(w,err);return};defer rows.Close();out:=[]map[string]any{}
	for rows.Next(){var id,name,host string;var cpu,slots int;var hb int64;if rows.Scan(&id,&name,&host,&cpu,&slots,&hb)==nil{out=append(out,map[string]any{"id":id,"name":name,"hostname":host,"cpu_cores":cpu,"slots":slots,"last_heartbeat":time.Unix(0,hb),"online":time.Since(time.Unix(0,hb))<10*time.Second})}};write(w,200,out)}
func(s *Service)submit(w http.ResponseWriter,r *http.Request){var q api.SubmitJobRequest;if decode(r,&q)!=nil{bad(w,"invalid JSON");return};if q.Type!="monte-carlo-pi"{bad(w,"supported job type: monte-carlo-pi");return};if q.Tasks<1||q.Tasks>1000||q.SamplesPerTask<100||q.SamplesPerTask>100000000{bad(w,"tasks must be 1..1000 and samples_per_task 100..100000000");return}
	job:=id();tx,err:=s.db.Begin();if err!=nil{internal(w,err);return};defer tx.Rollback();_,err=tx.Exec("INSERT INTO jobs(id,type,status,total_tasks,created_at) VALUES(?,?,?,?,?)",job,q.Type,"queued",q.Tasks,store.Now());if err!=nil{internal(w,err);return};tasks:=make([]string,0,q.Tasks)
	for i:=0;i<q.Tasks;i++{tid:=id();payload,_:=json.Marshal(map[string]any{"task_id":tid,"type":q.Type,"seed":rand.Int63(),"samples":q.SamplesPerTask});_,err=tx.Exec("INSERT INTO tasks(id,job_id,type,payload,status,max_attempts,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)",tid,job,q.Type,string(payload),"queued",s.cfg.MaxAttempts,store.Now(),store.Now());if err!=nil{internal(w,err);return};tasks=append(tasks,tid)}
	if err=tx.Commit();err!=nil{internal(w,err);return};write(w,201,api.SubmitJobResponse{JobID:job,TaskIDs:tasks})}
func(s *Service)jobs(w http.ResponseWriter,r *http.Request){rows,err:=s.db.Query("SELECT id,type,total_tasks,created_at FROM jobs ORDER BY created_at DESC LIMIT 100");if err!=nil{internal(w,err);return};defer rows.Close();out:=[]map[string]any{}
	for rows.Next(){var id,typ string;var total int;var ts int64;if rows.Scan(&id,&typ,&total,&ts)==nil{out=append(out,map[string]any{"id":id,"type":typ,"status":s.jobStatus(id,total),"total_tasks":total,"created_at":time.Unix(0,ts)})}};write(w,200,out)}
func(s *Service)job(w http.ResponseWriter,r *http.Request){job:=r.PathValue("id");var typ string;var total int;var created int64;err:=s.db.QueryRow("SELECT type,total_tasks,created_at FROM jobs WHERE id=?",job).Scan(&typ,&total,&created);if errors.Is(err,sql.ErrNoRows){write(w,404,map[string]string{"error":"job not found"});return};if err!=nil{internal(w,err);return}
	rows,err:=s.db.Query("SELECT id,status,attempt,fencing_token,worker_id,result,last_error FROM tasks WHERE job_id=? ORDER BY created_at",job);if err!=nil{internal(w,err);return};defer rows.Close();tasks:=[]map[string]any{};results:=[]map[string]any{}
	for rows.Next(){var tid,status string;var attempt int;var token int64;var worker,raw,reason sql.NullString;if rows.Scan(&tid,&status,&attempt,&token,&worker,&raw,&reason)==nil{m:=map[string]any{"id":tid,"status":status,"attempt":attempt,"fencing_token":token,"worker_id":worker.String,"error":reason.String};if raw.Valid{var v map[string]any;_ = json.Unmarshal([]byte(raw.String),&v);m["result"]=v;results=append(results,v)};tasks=append(tasks,m)}}
	response:=map[string]any{"id":job,"type":typ,"status":s.jobStatus(job,total),"total_tasks":total,"tasks":tasks,"created_at":time.Unix(0,created)}
	if len(results)==total{var samples,inside float64;for _,v:=range results{samples+=num(v["samples"]);inside+=num(v["inside"])};if samples>0{response["result"]=map[string]any{"pi_estimate":4*inside/samples,"samples":samples,"inside":inside}}};write(w,200,response)}
func num(v any)float64{f,_:=strconv.ParseFloat(fmt.Sprint(v),64);return f}
func(s *Service)jobStatus(job string,total int)string{var c,f,r int;_ = s.db.QueryRow("SELECT SUM(status='completed'),SUM(status='failed'),SUM(status='running') FROM tasks WHERE job_id=?",job).Scan(&c,&f,&r);if c==total{return "completed"};if f>0{return "failed"};if r>0{return "running"};return "queued"}
func(s *Service)claim(w http.ResponseWriter,r *http.Request){var q api.ClaimRequest;if decode(r,&q)!=nil||q.WorkerID==""{bad(w,"worker_id is required");return};tx,err:=s.db.Begin();if err!=nil{internal(w,err);return};defer tx.Rollback();now:=store.Now()
	_,err=tx.Exec("UPDATE tasks SET status=CASE WHEN attempt>=max_attempts THEN 'failed' ELSE 'queued' END,worker_id=NULL,lease_expires_at=NULL,updated_at=? WHERE status='running' AND lease_expires_at<?",now,now);if err!=nil{internal(w,err);return}
	var tid,job,typ,payload string;err=tx.QueryRow("SELECT id,job_id,type,payload FROM tasks WHERE status='queued' ORDER BY created_at LIMIT 1").Scan(&tid,&job,&typ,&payload);if errors.Is(err,sql.ErrNoRows){_ = tx.Commit();write(w,200,api.ClaimResponse{});return};if err!=nil{internal(w,err);return}
	res,err:=tx.Exec("UPDATE tasks SET status='running',worker_id=?,attempt=attempt+1,fencing_token=fencing_token+1,lease_expires_at=?,updated_at=? WHERE id=? AND status='queued'",q.WorkerID,now+s.cfg.LeaseDuration.Nanoseconds(),now,tid);if err!=nil{internal(w,err);return};affected,_:=res.RowsAffected();if affected!=1{write(w,409,map[string]string{"error":"claim race; retry"});return}
	var attempt int;var token,expiry int64;_ = tx.QueryRow("SELECT attempt,fencing_token,lease_expires_at FROM tasks WHERE id=?",tid).Scan(&attempt,&token,&expiry);if err=tx.Commit();err!=nil{internal(w,err);return};var p map[string]any;_ = json.Unmarshal([]byte(payload),&p)
	write(w,200,api.ClaimResponse{Task:&api.Task{ID:tid,JobID:job,Type:typ,Payload:p,WorkerID:q.WorkerID,FencingToken:token,LeaseExpiresAt:time.Unix(0,expiry)}})}
func(s *Service)ownedTask(w http.ResponseWriter,task,worker string,token int64)(*sql.Tx,bool){tx,err:=s.db.Begin();if err!=nil{internal(w,err);return nil,false};var owner,status string;var current int64;var expiry sql.NullInt64
	err=tx.QueryRow("SELECT worker_id,status,fencing_token,lease_expires_at FROM tasks WHERE id=?",task).Scan(&owner,&status,&current,&expiry);if errors.Is(err,sql.ErrNoRows){tx.Rollback();write(w,404,map[string]string{"error":"task not found"});return nil,false};if err!=nil{tx.Rollback();internal(w,err);return nil,false}
	if status!="running"||owner!=worker||current!=token||!expiry.Valid||expiry.Int64<store.Now(){tx.Rollback();write(w,409,map[string]string{"error":"stale lease, owner, or fencing token"});return nil,false};return tx,true}
func(s *Service)renew(w http.ResponseWriter,r *http.Request){var q api.RenewRequest;if decode(r,&q)!=nil||q.WorkerID==""{bad(w,"worker_id and fencing_token required");return};tx,ok:=s.ownedTask(w,r.PathValue("id"),q.WorkerID,q.FencingToken);if !ok{return};_,err:=tx.Exec("UPDATE tasks SET lease_expires_at=?,updated_at=? WHERE id=?",store.Now()+s.cfg.LeaseDuration.Nanoseconds(),store.Now(),r.PathValue("id"));if err!=nil{tx.Rollback();internal(w,err);return};if err=tx.Commit();err!=nil{internal(w,err);return};write(w,200,map[string]bool{"renewed":true})}
func(s *Service)result(w http.ResponseWriter,r *http.Request){var q api.ResultRequest;if decode(r,&q)!=nil||q.WorkerID==""||q.Result==nil{bad(w,"worker_id and result required");return};tx,ok:=s.ownedTask(w,r.PathValue("id"),q.WorkerID,q.FencingToken);if !ok{return};raw,_:=json.Marshal(q.Result);_,err:=tx.Exec("UPDATE tasks SET status='completed',result=?,worker_id=NULL,lease_expires_at=NULL,updated_at=? WHERE id=?",string(raw),store.Now(),r.PathValue("id"));if err!=nil{tx.Rollback();internal(w,err);return};if err=tx.Commit();err!=nil{internal(w,err);return};write(w,200,map[string]bool{"accepted":true})}
func(s *Service)fail(w http.ResponseWriter,r *http.Request){var q api.FailRequest;if decode(r,&q)!=nil||q.WorkerID==""{bad(w,"worker_id and fencing_token required");return};tx,ok:=s.ownedTask(w,r.PathValue("id"),q.WorkerID,q.FencingToken);if !ok{return};_,err:=tx.Exec("UPDATE tasks SET status=CASE WHEN attempt>=max_attempts THEN 'failed' ELSE 'queued' END,worker_id=NULL,lease_expires_at=NULL,last_error=?,updated_at=? WHERE id=?",q.Error,store.Now(),r.PathValue("id"));if err!=nil{tx.Rollback();internal(w,err);return};if err=tx.Commit();err!=nil{internal(w,err);return};write(w,200,map[string]bool{"accepted":true})}
