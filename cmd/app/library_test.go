package main
import("context";"encoding/json";"net/url";"strings";"testing";"time")
func TestLibrary315Priority(t *testing.T){q:=[]Order{{ID:"local-1",Status:statusWaiting},{ID:"viewer",Status:statusWaiting},{ID:"local-2",Status:statusWaiting}};if nextOrderIndex(q)!=1{t.Fatal("viewer priority")};q[1].Status=statusPlaying;if nextOrderIndex(q)!=0{t.Fatal("local priority")};if nextOrderIndex(nil)!=-1{t.Fatal("empty")}}
func TestLibrary315IDs(t *testing.T){for _,s:=range []string{"","../1","1:2","1?x","abc"}{if libraryID(s){t.Fatal(s)}};if !libraryID("123"){t.Fatal("valid")}}
func TestLibrary315AccountIsolation(t *testing.T){
 old:=libraryGet;defer func(){libraryGet=old;libraryCache.token="";libraryCache.at=time.Time{}}()
 calls:=0;libraryGet=func(ctx context.Context,u,token string,out any,xml bool)error{calls++;raw:=`{"result":{"account":{"uid":123}}}`;if strings.Contains(u,"/likes/tracks"){raw=`{"result":{"library":{"tracks":[{"id":"12"},{"id":12},{"id":"13"}]}}}`};return json.Unmarshal([]byte(raw),out)}
 uid,ids,e:=libraryLikes(context.Background(),"test-a",true);if e!=nil||uid!="123"||len(ids)!=2{t.Fatal(uid,ids,e)}
 _,_,_=libraryLikes(context.Background(),"test-a",false);if calls!=2{t.Fatal(calls)}
 _,_,_=libraryLikes(context.Background(),"test-b",false);if calls!=4{t.Fatal("cache crossed accounts",calls)}
}
func TestLibrary315Details(t *testing.T){old:=libraryPost;defer func(){libraryPost=old}();libraryPost=func(ctx context.Context,path,token string,v url.Values,out any)error{if path!="/tracks"||v.Get("track-ids")!="12,13"{t.Fatal(path,v)};return json.Unmarshal([]byte(`{"result":[{"id":"12","title":"A","available":true}]}`),out)};ts,e:=libraryDetails(context.Background(),"x",[]string{"12","13"});if e!=nil||len(ts)!=1||!libraryTrack(ts[0],map[string]bool{"12":true}).Liked{t.Fatal(ts,e)}}
