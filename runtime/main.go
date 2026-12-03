package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "os"
 "path/filepath"
 "regexp"
 "strings"
)

type Task struct {
 ID string `json:"id"`
 Scope string `json:"scope"`
 Criteria []string `json:"criteria"`
 Depends []string `json:"depends_on"`
 Status string `json:"status"`
 Attempt int `json:"attempt"`
 Evidence string `json:"evidence,omitempty"`
}
type State struct {
 Approval *string `json:"approval"`
 Tasks []Task `json:"tasks"`
 Candidate *string `json:"candidate"`
 Review *string `json:"review"`
 Verification *string `json:"verification"`
 Repairs int `json:"repairs"`
 Blocked bool `json:"blocked"`
 RepairEvidence string `json:"repair_evidence,omitempty"`
}
type Options struct {
 File, Task, Evidence, Candidate string
 Attempt int
 Confirm bool
}
func fail(s string) error { return errors.New(s) }
func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func nonempty(s string) bool { return strings.TrimSpace(s)!="" }
func ptr(s string) *string { return &s }
func equals(p *string,s string) bool { return p!=nil && *p==s }
func readJSON(path string, v any) error {
 b,e:=os.ReadFile(path); if e!=nil{return e}; return json.Unmarshal(b,v)
}
func save(path string,v any) error {
 f,e:=os.CreateTemp(filepath.Dir(path),".state-*");if e!=nil{return e}
 defer os.Remove(f.Name())
 enc:=json.NewEncoder(f);enc.SetIndent("","  ")
 e=enc.Encode(v);if e==nil{e=f.Sync()}; ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}
 return replaceFile(f.Name(),path)
}
func location(project,name string)(string,error){
 if !regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,63}$").MatchString(name){return "",fail("invalid run name")}
 root,e:=filepath.Abs(project);if e!=nil{return "",e};root,e=filepath.EvalSymlinks(root);if e!=nil{return "",e}
 info,e:=os.Stat(root);if e!=nil{return "",e};if !info.IsDir(){return "",fail("project must be a directory")}
 path:=root
 for _,part:=range []string{".engineering","runs",name}{
  path=filepath.Join(path,part)
  info,e:=os.Lstat(path)
  if os.IsNotExist(e){continue};if e!=nil{return "",e}
  if info.Mode()&os.ModeSymlink!=0 || !info.IsDir(){return "",fail("run path must not contain symlinks or non-directories")}
  resolved,e:=filepath.EvalSymlinks(path);if e!=nil{return "",e}
  rel,e:=filepath.Rel(root,resolved);if e!=nil||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return "",fail("run escapes project")}
 }
 return path,nil
}
func specHash(run string)(string,error){
 b,e:=os.ReadFile(filepath.Join(run,"spec.md"));if e!=nil{return "",e};return hash(b),nil
}
func initialize(run,file string)error{
 b,e:=os.ReadFile(file);if e!=nil{return e};if !nonempty(string(b)){return fail("empty specification")}
 if e=os.MkdirAll(filepath.Dir(run),0700);e!=nil{return e};if e=os.Mkdir(run,0700);e!=nil{return e}
 if e=os.WriteFile(filepath.Join(run,"spec.md"),b,0600);e!=nil{return e}
 return save(filepath.Join(run,"state.json"),State{Tasks:[]Task{}})
}
func validatePlan(tasks []Task)error{
 if len(tasks)==0{return fail("nonempty plan required")}
 seen:=map[string]bool{}
 for i:=range tasks{
  t:=&tasks[i]
  if !regexp.MustCompile("^[a-zA-Z0-9_-]+$").MatchString(t.ID)||seen[t.ID]{return fail("invalid task id")}
  if !nonempty(t.Scope)||len(t.Criteria)==0{return fail("scope and criteria required")}
  for _,c:=range t.Criteria{if !nonempty(c){return fail("empty criterion")}}
  for _,d:=range t.Depends{if !seen[d]{return fail("dependencies must precede task")}}
  seen[t.ID]=true;t.Status="pending";t.Attempt=0;t.Evidence=""
  if t.Depends==nil{t.Depends=[]string{}}
 }
 return nil
}
func mutate(s *State, action string,o Options, digest string)error{
 if action=="approve"{
  if len(s.Tasks)>0{return fail("start a new run to change approved scope")};if !o.Confirm{return fail("explicit human confirmation required")}
  s.Approval=ptr(digest);return nil
 }
 if !equals(s.Approval,digest){return fail("specification not approved or changed")}
 if s.Blocked{return fail("run blocked; review evidence")}
 switch action{
 case "plan":
  if len(s.Tasks)>0{return fail("plan already exists")}
  var tasks []Task;if e:=readJSON(o.File,&tasks);e!=nil{return e};if e:=validatePlan(tasks);e!=nil{return e};s.Tasks=tasks
 case "claim":
  done:=map[string]bool{}
  for _,t:=range s.Tasks{if t.Status=="running"||t.Status=="blocked"{return fail("active or blocked task exists")};done[t.ID]=t.Status=="passed"}
  for i:=range s.Tasks{
   t:=&s.Tasks[i];if t.Status!="pending"{continue}
   ready:=true;for _,d:=range t.Depends{if !done[d]{ready=false}}
   if ready{t.Status="running";return nil}
  };return fail("no ready task")
 case "pass","fail","recover":
  for i:=range s.Tasks{
   t:=&s.Tasks[i]
   if t.ID!=o.Task||t.Status!="running"||t.Attempt!=o.Attempt{continue}
   if !nonempty(o.Evidence){return fail("evidence required")};t.Evidence=o.Evidence
   if action=="pass"{t.Status="passed"}else if t.Attempt>=2{t.Status="blocked"}else{t.Attempt++;t.Status="pending"};return nil
  };return fail("no matching active attempt")
 case "candidate":
  if len(s.Tasks)==0{return fail("unfinished tasks")};for _,t:=range s.Tasks{if t.Status!="passed"{return fail("unfinished tasks")}}
  if !nonempty(o.Candidate){return fail("candidate required")}
  s.Candidate=ptr(o.Candidate);s.Review=nil;s.Verification=nil
 case "repair":
  if !equals(s.Candidate,o.Candidate)||!nonempty(o.Candidate){return fail("stale candidate")}
  if !nonempty(o.Evidence){return fail("failure evidence required")}
  found:=false;for _,t:=range s.Tasks{if t.ID==o.Task{found=true}};if !found{return fail("unknown repair task")}
  s.RepairEvidence=o.Evidence;s.Candidate=nil;s.Review=nil;s.Verification=nil
  if s.Repairs>=2{s.Blocked=true;return nil};s.Repairs++
  affected:=map[string]bool{o.Task:true}
  for i:=range s.Tasks{
   t:=&s.Tasks[i];for _,d:=range t.Depends{if affected[d]{affected[t.ID]=true}}
   if !affected[t.ID]{continue}
   if t.Attempt>=2{s.Blocked=true;t.Status="blocked"}else{t.Attempt++;t.Status="pending";t.Evidence=""}
  }
 case "review","verification":
  if !equals(s.Candidate,o.Candidate)||!nonempty(o.Candidate){return fail("stale candidate")}
  if action=="verification"&&s.Review==nil{return fail("review required")}
  if !nonempty(o.Evidence){return fail("evidence required")}
  if action=="review"{s.Review=ptr(o.Evidence);s.Verification=nil}else{s.Verification=ptr(o.Evidence)}
 default:return fail("unknown action")
 }
 return nil
}
func execute(project,name,action string,o Options)(map[string]any,error){
 run,e:=location(project,name);if e!=nil{return nil,e}
 if action=="init"{if e=initialize(run,o.File);e!=nil{return nil,e}}
 if action!="init"&&action!="status"{
  lock:=filepath.Join(run,".lock")
  f,e:=os.OpenFile(lock,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return nil,e}
  defer os.Remove(lock);fmt.Fprint(f,os.Getpid());if e=f.Close();e!=nil{return nil,e}
 }
 var s State
 path:=filepath.Join(run,"state.json")
 if e=readJSON(path,&s);e!=nil{return nil,e}
 digest,e:=specHash(run);if e!=nil{return nil,e}
 if action!="init"&&action!="status"{
  if e=mutate(&s,action,o,digest);e!=nil{return nil,e};if e=save(path,s);e!=nil{return nil,e}
 }
 b,e:=json.Marshal(s);if e!=nil{return nil,e};var out map[string]any
 if e=json.Unmarshal(b,&out);e!=nil{return nil,e}
 current:=equals(s.Approval,digest)
 out["approval_current"]=current;out["ready_for_review"]=current&&!s.Blocked&&s.Review!=nil&&s.Verification!=nil
 return out,nil
}
func run(args []string)error{
 if len(args)==1&&(args[0]=="--help"||args[0]=="-h"){fmt.Println("engineering PROJECT RUN ACTION [--file PATH --confirm --task ID --attempt N --evidence TEXT --candidate ID]");return nil}
 if len(args)<3{return fail("usage: engineering PROJECT RUN ACTION [options]; use --help")}
 flags:=flag.NewFlagSet(args[2],flag.ContinueOnError);flags.SetOutput(os.Stderr)
 var o Options
 flags.StringVar(&o.File,"file","","input file");flags.BoolVar(&o.Confirm,"confirm",false,"human confirmed")
 flags.StringVar(&o.Task,"task","","task ID");flags.IntVar(&o.Attempt,"attempt",-1,"attempt number")
 flags.StringVar(&o.Evidence,"evidence","","evidence");flags.StringVar(&o.Candidate,"candidate","","candidate ID")
 if e:=flags.Parse(args[3:]);e!=nil{return e};if flags.NArg()!=0{return fail("unexpected arguments")}
 out,e:=execute(args[0],args[1],args[2],o);if e!=nil{return e}
 var b bytes.Buffer;enc:=json.NewEncoder(&b);enc.SetIndent("","  ");if e=enc.Encode(out);e!=nil{return e};_,e=os.Stdout.Write(b.Bytes());return e
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,"BLOCKED:",e);os.Exit(1)}}
