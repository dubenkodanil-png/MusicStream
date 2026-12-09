package main
import("context";"testing";"io";"encoding/json";"strings")
func TestOrderLog318Cancel(t *testing.T){
 old:=refundHTTP;defer func(){refundHTTP=old}()
 o:=OrderLogEntry{OrderID:"order",RewardID:"reward",BroadcasterID:"123"}
 calls:=0;refundHTTP=func(ctx context.Context,method,u string,body io.Reader,h map[string]string,out any)error{calls++;if !strings.Contains(u,"reward_id=reward")||!strings.Contains(u,"id=order"){t.Fatal(u)};status:="UNFULFILLED";if method=="PATCH"{status="CANCELED";b,_:=io.ReadAll(body);if string(b)!=`{"status":"CANCELED"}`{t.Fatal(string(b))}};return json.Unmarshal([]byte(`{"data":[{"id":"order","status":"`+status+`","broadcaster_id":"123","reward":{"id":"reward"}}]}`),out)}
 if e:=cancelRedemption(context.Background(),Config{},o);e!=nil||calls!=2{t.Fatal(e,calls)}
 refundHTTP=func(ctx context.Context,method,u string,body io.Reader,h map[string]string,out any)error{if method!="GET"{t.Fatal("already canceled")};return json.Unmarshal([]byte(`{"data":[{"id":"order","status":"CANCELED","broadcaster_id":"123","reward":{"id":"reward"}}]}`),out)}
 if e:=cancelRedemption(context.Background(),Config{},o);e!=nil{t.Fatal(e)}
}
func TestOrderLog318Remove(t *testing.T){
 oldDir,oldQueue,oldLog,oldCfg,oldPlayback:=dir,queue,orderLog,cfg,playback;defer func(){dir=oldDir;queue=oldQueue;orderLog=oldLog;cfg=oldCfg;playback=oldPlayback}()
 dir=t.TempDir();orderLog=nil;playback=PlayerSession{ID:"active"};queue=[]Order{{ID:"active",User:"A",Status:statusPlaying},{ID:"viewer",User:"B",RewardID:"reward",BroadcasterID:"123",Status:statusWaiting},{ID:"local-a",User:"Стример",Status:statusWaiting}}
 if e:=removeOrdersLocked("viewer",false);e!=nil{t.Fatal(e)}
 if len(queue)!=2||len(orderLog)!=1||orderLog[0].Refund!=refundPending||orderLog[0].RewardID!="reward"{t.Fatal(queue,orderLog)}
 if e:=removeOrdersLocked("",true);e!=nil||len(queue)!=1||queue[0].ID!="active"||orderLog[0].Refund!=refundNone{t.Fatal(e,queue,orderLog)}
}

func TestOrderLog318Fulfilled(t *testing.T){old:=refundHTTP;defer func(){refundHTTP=old}();o:=OrderLogEntry{OrderID:"order",RewardID:"reward",BroadcasterID:"123"};refundHTTP=func(ctx context.Context,method,u string,body io.Reader,h map[string]string,out any)error{if method!="GET"{t.Fatal("must not cancel fulfilled")};return json.Unmarshal([]byte(`{"data":[{"id":"order","status":"FULFILLED","broadcaster_id":"123","reward":{"id":"reward"}}]}`),out)};if e:=cancelRedemption(context.Background(),Config{},o);e==nil{t.Fatal("fulfilled must fail")}}
