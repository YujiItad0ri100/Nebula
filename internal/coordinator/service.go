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
	page := `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Nebula · Control Plane</title>
<style>
:root{color-scheme:dark;--bg:#080d18;--panel:#101a2b;--line:#26364e;--muted:#91a1b8;--text:#e8eef8;--blue:#7dd3fc;--green:#4ade80;--red:#fb7185;--amber:#fbbf24;font-family:Inter,ui-sans-serif,system-ui,-apple-system,sans-serif}
*{box-sizing:border-box}body{margin:0;background:radial-gradient(ellipse at 12% 0%,#152b49 0,transparent 36%),var(--bg);color:var(--text)}
header{height:72px;border-bottom:1px solid var(--line);display:flex;align-items:center;justify-content:space-between;padding:0 max(22px,calc((100vw - 1220px)/2));background:#09111fdd;position:sticky;top:0;backdrop-filter:blur(12px);z-index:2}
.brand{display:flex;align-items:center;gap:12px;font-weight:750;letter-spacing:.02em}.logo{width:34px;height:34px;border-radius:10px;background:linear-gradient(135deg,#38bdf8,#6366f1);display:grid;place-items:center;color:#07111f;font-weight:900}
.muted{color:var(--muted)}button,.button{border:1px solid #35506f;background:#14243a;color:#dbeafe;border-radius:9px;padding:9px 13px;font-weight:650;cursor:pointer}button:hover{border-color:var(--blue);background:#1b3451}button.primary{background:#0369a1;border-color:#0284c7;color:white}button:disabled{opacity:.5;cursor:wait}
main{max-width:1220px;margin:0 auto;padding:30px 22px 60px}.heading{display:flex;justify-content:space-between;align-items:flex-end;gap:20px;margin-bottom:24px}.eyebrow{font-size:11px;letter-spacing:.16em;text-transform:uppercase;color:var(--blue);font-weight:750}h1{font-size:30px;margin:7px 0 5px}h2{font-size:16px;margin:0}.sub{color:var(--muted);font-size:13px}.status{display:inline-flex;gap:8px;align-items:center;color:#86efac;border:1px solid #225b49;background:#0d2b24;padding:7px 11px;border-radius:99px;font-size:12px}.dot{width:7px;height:7px;background:var(--green);border-radius:50%}
.stats{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:14px;margin-bottom:18px}.stat,.panel{border:1px solid var(--line);background:linear-gradient(145deg,#111d30,#0d1726);border-radius:14px}.stat{padding:17px}.stat .label{color:var(--muted);font-size:12px}.stat .value{font-size:28px;font-weight:750;margin-top:8px;font-variant-numeric:tabular-nums}.layout{display:grid;grid-template-columns:1fr 1fr;gap:16px}.panel{padding:18px;min-width:0}.panel-head{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:15px}.table-wrap{overflow:auto}table{width:100%;border-collapse:collapse;font-size:13px}th{text-align:left;color:var(--muted);font-size:11px;font-weight:650;text-transform:uppercase;letter-spacing:.06em;padding:10px 8px;border-bottom:1px solid var(--line)}td{padding:12px 8px;border-bottom:1px solid #1d2a3d;vertical-align:middle}tr:last-child td{border-bottom:0}.pill{display:inline-block;padding:4px 8px;border-radius:99px;font-size:11px;background:#26364b;color:#cbd5e1}.pill.online,.pill.completed{background:#123a2d;color:#86efac}.pill.offline,.pill.failed{background:#401f2b;color:#fda4af}.pill.running{background:#123653;color:#7dd3fc}.pill.queued{background:#3a3017;color:#fcd34d}.empty{padding:26px 10px;text-align:center;color:var(--muted);font-size:13px}.job-form{display:grid;grid-template-columns:1.2fr .7fr 1fr auto;gap:9px;margin:12px 0 14px}input,select{min-width:0;width:100%;padding:10px 11px;border:1px solid #344760;border-radius:9px;background:#0a1422;color:var(--text)}label{display:block;color:var(--muted);font-size:11px;margin-bottom:6px}.detail{margin-top:12px;border-top:1px solid var(--line);padding-top:12px}.task-row{display:flex;justify-content:space-between;gap:12px;padding:8px 0;border-bottom:1px solid #1d2a3d;font-size:12px}.notice{font-size:12px;color:var(--muted);margin-top:10px;min-height:18px}.error{color:#fda4af}.footer{color:#64748b;font-size:11px;margin-top:22px}
@media(max-width:850px){.stats{grid-template-columns:repeat(2,1fr)}.layout{grid-template-columns:1fr}}@media(max-width:560px){header{padding:0 15px}.heading{align-items:flex-start;flex-direction:column}.job-form{grid-template-columns:1fr 1fr}.job-form button{grid-column:span 2}.stats{gap:9px}.stat{padding:13px}.stat .value{font-size:23px}}
</style></head>
<body>
<header><div class="brand"><div class="logo">N</div><div>Nebula <span class="muted" style="font-weight:450">/ Control Plane</span></div></div><button id="refresh">↻ Refresh</button></header>
<main>
<div class="heading"><div><div class="eyebrow">Distributed compute runtime</div><h1>Coordinator dashboard</h1><div class="sub">Monitor workers, submit compute jobs, and inspect task execution.</div></div><div class="status"><span class="dot"></span><span id="connection">Connecting…</span></div></div>
<section class="stats">
<div class="stat"><div class="label">Workers online</div><div class="value" id="online">—</div></div>
<div class="stat"><div class="label">Total workers</div><div class="value" id="totalWorkers">—</div></div>
<div class="stat"><div class="label">Jobs tracked</div><div class="value" id="totalJobs">—</div></div>
<div class="stat"><div class="label">Tasks running</div><div class="value" id="running">—</div></div>
</section>
<div class="layout">
<section class="panel"><div class="panel-head"><h2>Workers</h2><span class="sub" id="workerUpdated">Live status</span></div><div class="table-wrap"><table><thead><tr><th>Worker</th><th>Host</th><th>Slots</th><th>Status</th></tr></thead><tbody id="workers"><tr><td colspan="4" class="empty">Loading workers…</td></tr></tbody></table></div><div class="notice">A worker is online when its heartbeat was received within the last 10 seconds.</div></section>
<section class="panel"><div class="panel-head"><h2>Submit a job</h2><span class="sub">Monte Carlo π</span></div>
<form id="jobForm"><div class="job-form"><div><label for="tasks">Number of tasks</label><input id="tasks" type="number" min="1" max="1000" value="8" required></div><div><label for="samples">Samples / task</label><input id="samples" type="number" min="100" max="100000000" value="100000" required></div><div><label for="jobType">Workload</label><select id="jobType"><option value="monte-carlo-pi">Monte Carlo π</option></select></div><button class="primary" id="submit" type="submit">Submit job</button></div></form><div id="formNotice" class="notice">Jobs are queued until a worker claims their tasks.</div>
<div class="panel-head" style="margin-top:20px"><h2>Recent jobs</h2><span class="sub">Latest 100</span></div><div class="table-wrap"><table><thead><tr><th>Job</th><th>Tasks</th><th>Status</th><th></th></tr></thead><tbody id="jobs"><tr><td colspan="4" class="empty">Loading jobs…</td></tr></tbody></table></div><div id="jobDetail" class="detail" hidden></div>
</section></div><div class="footer">Nebula coordinator · API: /v1/workers · /v1/jobs · /metrics · Auto-refresh every 4 seconds</div>
</main>
<script>
const $=id=>document.getElementById(id);let selectedJob=null;
async function api(path,options){const res=await fetch(path,options);const data=await res.json().catch(()=>({}));if(!res.ok)throw new Error(data.error||('HTTP '+res.status));return data}
function pill(status){return '<span class="pill '+status+'">'+status+'</span>'}
function short(id){return id.length>12?id.slice(0,8)+'…':id}
async function loadWorkers(){const data=await api('/v1/workers');$('online').textContent=data.filter(x=>x.online).length;$('totalWorkers').textContent=data.length;$('workers').innerHTML=data.length?data.map(w=>'<tr><td><strong>'+escapeHtml(w.name)+'</strong><div class="sub">'+escapeHtml(short(w.id))+'</div></td><td>'+escapeHtml(w.hostname)+'</td><td>'+w.slots+'/'+w.cpu_cores+'</td><td>'+pill(w.online?'online':'offline')+'</td></tr>').join(''):'<tr><td colspan="4" class="empty">No workers registered yet. Start a worker service to connect it.</td></tr>';$('workerUpdated').textContent='Updated '+new Date().toLocaleTimeString()}
async function loadJobs(){const data=await api('/v1/jobs');$('totalJobs').textContent=data.length;$('running').textContent=data.reduce((a,j)=>a+(j.status==='running'?1:0),0);$('jobs').innerHTML=data.length?data.map(j=>'<tr><td title="'+j.id+'">'+escapeHtml(short(j.id))+'</td><td>'+j.total_tasks+'</td><td>'+pill(j.status)+'</td><td><button data-job="'+j.id+'">Inspect</button></td></tr>').join(''):'<tr><td colspan="4" class="empty">No jobs yet. Submit your first job above.</td></tr>';document.querySelectorAll('[data-job]').forEach(b=>b.addEventListener('click',()=>showJob(b.dataset.job)))}
async function showJob(id){selectedJob=id;const j=await api('/v1/jobs/'+encodeURIComponent(id));const tasks=j.tasks||[];$('jobDetail').hidden=false;$('jobDetail').innerHTML='<div class="panel-head"><h2>Job '+escapeHtml(short(j.id))+'</h2>'+pill(j.status)+'</div><div class="sub">'+escapeHtml(j.type)+' · '+tasks.length+' tasks</div>'+(j.result?'<p>π estimate: <strong>'+Number(j.result.pi_estimate).toFixed(10)+'</strong></p>':'')+tasks.map(t=>'<div class="task-row"><span>'+escapeHtml(short(t.id))+' · '+escapeHtml(t.worker_id||'unassigned')+'</span><span>'+pill(t.status)+'</span></div>').join('')}
async function refresh(){try{await Promise.all([loadWorkers(),loadJobs()]);$('connection').textContent='Coordinator connected';$('connection').parentElement.style.color='#86efac'}catch(e){$('connection').textContent='API error: '+e.message;$('connection').parentElement.style.color='#fda4af'}}
function escapeHtml(v){return String(v??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]))}
$('jobForm').addEventListener('submit',async e=>{e.preventDefault();const btn=$('submit');btn.disabled=true;$('formNotice').textContent='Submitting…';$('formNotice').className='notice';try{const result=await api('/v1/jobs',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({type:$('jobType').value,tasks:Number($('tasks').value),samples_per_task:Number($('samples').value)})});$('formNotice').textContent='Job submitted: '+result.job_id;await refresh();await showJob(result.job_id)}catch(err){$('formNotice').textContent=err.message;$('formNotice').className='notice error'}finally{btn.disabled=false}});
$('refresh').addEventListener('click',refresh);refresh();setInterval(refresh,4000);
</script></body></html>`
	_,_ = fmt.Fprint(w,page)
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
