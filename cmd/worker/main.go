package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/YujiItad0ri100/Nebula/internal/api"
)

func main() {
	base:=env("NEBULA_COORDINATOR","http://localhost:8080")
	name:=env("NEBULA_WORKER_NAME",hostname())
	cpp:=env("NEBULA_CPP_BIN","./build/cpp/nebula-compute")
	hb:=parseDuration("NEBULA_HEARTBEAT_INTERVAL",2*time.Second)
	poll:=parseDuration("NEBULA_POLL_INTERVAL",500*time.Millisecond)
	client:=&http.Client{Timeout:10*time.Second}
	var registered api.RegisterWorkerResponse
	if err:=post(client,base+"/v1/workers/register",api.RegisterWorkerRequest{Name:name,Hostname:hostname(),CPUCores:runtime.NumCPU(),Slots:1},&registered);err!=nil{log.Fatalf("register worker: %v",err)}
	log.Printf("registered worker %s (%s)",name,registered.WorkerID)
	go func(){
		t:=time.NewTicker(hb);defer t.Stop()
		for range t.C { var out map[string]any; if err:=post(client,base+"/v1/workers/heartbeat",api.HeartbeatRequest{WorkerID:registered.WorkerID,Slots:1},&out);err!=nil{log.Printf("heartbeat: %v",err)} }
	}()
	for {
		var claim api.ClaimResponse
		err:=post(client,base+"/v1/tasks/claim",api.ClaimRequest{WorkerID:registered.WorkerID},&claim)
		if err!=nil{log.Printf("claim: %v",err);time.Sleep(poll);continue}
		if claim.Task==nil{time.Sleep(poll);continue}
		execute(context.Background(),client,base,cpp,*claim.Task)
	}
}
func execute(ctx context.Context,c *http.Client,base,cpp string,task api.Task){
	input,_:=json.Marshal(task.Payload)
	cmd:=exec.CommandContext(ctx,cpp);cmd.Stdin=bytes.NewReader(input)
	var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
	if err:=cmd.Run();err!=nil{log.Printf("task %s compute failed: %v: %s",task.ID,err,stderr.String());_ = post(c,base+"/v1/tasks/"+task.ID+"/fail",api.FailRequest{WorkerID:task.WorkerID,FencingToken:task.FencingToken,Error:err.Error()},nil);return}
	var result map[string]any
	if err:=json.Unmarshal(stdout.Bytes(),&result);err!=nil{_ = post(c,base+"/v1/tasks/"+task.ID+"/fail",api.FailRequest{WorkerID:task.WorkerID,FencingToken:task.FencingToken,Error:"invalid compute output"},nil);return}
	if err:=post(c,base+"/v1/tasks/"+task.ID+"/result",api.ResultRequest{WorkerID:task.WorkerID,FencingToken:task.FencingToken,Result:result},nil);err!=nil{log.Printf("task %s result rejected: %v",task.ID,err)}else{log.Printf("completed task %s",task.ID)}
}
func post(c *http.Client,url string,body,out any)error{
	b,e:=json.Marshal(body);if e!=nil{return e}
	req,e:=http.NewRequest(http.MethodPost,url,bytes.NewReader(b));if e!=nil{return e};req.Header.Set("Content-Type","application/json")
	resp,e:=c.Do(req);if e!=nil{return e};defer resp.Body.Close()
	if resp.StatusCode<200||resp.StatusCode>=300{return fmt.Errorf("HTTP %d",resp.StatusCode)}
	if out!=nil{return json.NewDecoder(resp.Body).Decode(out)};return nil
}
func env(k,f string)string{if v:=os.Getenv(k);v!=""{return v};return f}
func hostname()string{h,e:=os.Hostname();if e!=nil{return "nebula-worker"};return h}
func parseDuration(k string,f time.Duration)time.Duration{v:=os.Getenv(k);if v==""{return f};d,e:=time.ParseDuration(v);if e!=nil{log.Fatalf("invalid %s: %v",k,e)};return d}
