package main
import("os";"path/filepath";"testing";"encoding/json")
func TestWorkflow(t *testing.T){
 root:=t.TempDir();spec:=filepath.Join(root,"draft.md");plan:=filepath.Join(root,"plan.json")
 if e:=os.WriteFile(spec,[]byte("Fix increment"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(plan,[]byte(`[{"id":"a","scope":"fix","criteria":["test"]},{"id":"b","scope":"integration","criteria":["build"],"depends_on":["a"]}]`),0600);e!=nil{t.Fatal(e)}
 call:=func(action string,o Options,ok bool)map[string]any{t.Helper();s,e:=execute(root,"counter",action,o);if (e==nil)!=ok{t.Fatalf("%s: %v",action,e)};return s}
 call("init",Options{File:spec},true);call("plan",Options{File:plan},false);call("approve",Options{},false);call("approve",Options{Confirm:true},true);call("plan",Options{File:plan},true)
 call("claim",Options{},true);call("claim",Options{},false);call("pass",Options{Task:"a",Attempt:1,Evidence:"stale"},false)
 call("pass",Options{Task:"a",Evidence:"test"},true);call("claim",Options{},true);call("pass",Options{Task:"b",Evidence:"build"},true)
 call("candidate",Options{},false);call("candidate",Options{Candidate:"diff1"},true);call("verification",Options{Candidate:"diff1",Evidence:"test"},false);call("review",Options{Candidate:"diff1",Evidence:"review"},true);call("verification",Options{Candidate:"diff2",Evidence:"test"},false)
 s:=call("verification",Options{Candidate:"diff1",Evidence:"test"},true);if s["ready_for_review"]!=true{t.Fatal(s)}
 call("repair",Options{Task:"a",Candidate:"diff1",Evidence:"failure"},true);call("verification",Options{Candidate:"diff1",Evidence:"stale"},false)
 s=call("claim",Options{},true);b,_:=json.Marshal(s["tasks"]);var tasks []Task;json.Unmarshal(b,&tasks);if tasks[0].Attempt!=1||tasks[0].Status!="running"||tasks[1].Status!="pending"{t.Fatal(tasks)}
 call("recover",Options{Task:"a",Attempt:1,Evidence:"worker stopped"},true);call("claim",Options{},true);call("fail",Options{Task:"a",Attempt:2,Evidence:"failure"},true);call("claim",Options{},false)
}
func TestLegacyAndChangedSpec(t *testing.T){
 root:=t.TempDir();run,e:=location(root,"legacy");if e!=nil{t.Fatal(e)};os.MkdirAll(run,0700)
 spec:=[]byte("original");os.WriteFile(filepath.Join(run,"spec.md"),spec,0600)
 legacy:=map[string]any{"approval":hash(spec),"tasks":[]map[string]any{{"id":"a","scope":"fix","criteria":[]string{"test"},"depends_on":[]string{},"status":"running","attempt":0}},"candidate":nil,"review":nil,"verification":nil}
 if e=save(filepath.Join(run,"state.json"),legacy);e!=nil{t.Fatal(e)}
 if _,e=execute(root,"legacy","pass",Options{Task:"a",Evidence:"test"});e!=nil{t.Fatal(e)}
 os.WriteFile(filepath.Join(run,"spec.md"),[]byte("changed"),0600)
 if _,e=execute(root,"legacy","candidate",Options{Candidate:"diff"});e==nil{t.Fatal("stale approval accepted")}
}
func TestLockAndInvalidName(t *testing.T){
 root:=t.TempDir();if _,e:=location(root,"../escape");e==nil{t.Fatal("accepted invalid name")}
 spec:=filepath.Join(root,"draft");os.WriteFile(spec,[]byte("spec"),0600)
 if _,e:=execute(root,"run","init",Options{File:spec});e!=nil{t.Fatal(e)}
 dir,_:=location(root,"run");os.WriteFile(filepath.Join(dir,".lock"),[]byte("active"),0600)
 if _,e:=execute(root,"run","approve",Options{Confirm:true});e==nil{t.Fatal("accepted concurrent mutation")}
}
