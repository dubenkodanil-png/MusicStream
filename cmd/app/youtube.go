package main
import (
 "context"
 _ "embed"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
)
var ytIDRE=regexp.MustCompile("^[A-Za-z0-9_-]{11}$")
func youtubeID(raw string)string{
 u,e:=url.Parse(strings.TrimSpace(raw));if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""{return ""}
 var id string
 switch strings.ToLower(u.Hostname()){
 case "youtu.be":id=strings.TrimPrefix(u.Path,"/")
 case "youtube.com","www.youtube.com","m.youtube.com","music.youtube.com":
  if u.Path=="/watch"{id=u.Query().Get("v")}else if strings.HasPrefix(u.Path,"/shorts/"){id=strings.TrimPrefix(u.Path,"/shorts/")}else if strings.HasPrefix(u.Path,"/live/"){id=strings.TrimPrefix(u.Path,"/live/")}else if strings.HasPrefix(u.Path,"/embed/"){id=strings.TrimPrefix(u.Path,"/embed/")}
 }
 if !ytIDRE.MatchString(id){return ""};return id
}
var ytHTTP=&http.Client{Timeout:8*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
func resolveYouTube(ctx context.Context,id string) Track{
 if !ytIDRE.MatchString(id){return Track{}}
 t:=Track{Service:"YouTube"}
 q:=url.Values{"url":{"https://www.youtube.com/watch?v="+id},"format":{"json"}}
 req,e:=http.NewRequestWithContext(ctx,"GET","https://www.youtube.com/oembed?"+q.Encode(),nil);if e!=nil{return t}
 resp,e:=ytHTTP.Do(req);if e!=nil{return t};defer resp.Body.Close();if resp.StatusCode!=200{return t}
 var data struct{Title string;Author string `json:"author_name"`;Thumb string `json:"thumbnail_url"`}
 if json.NewDecoder(io.LimitReader(resp.Body,65536)).Decode(&data)!=nil{return t}
 t.Title,t.Artist=data.Title,data.Author
 if u,e:=url.Parse(data.Thumb);e==nil&&u.Scheme=="https"&&u.Host=="i.ytimg.com"&&u.User==nil&&strings.HasPrefix(u.Path,"/vi/"+id+"/") {t.CoverURL=u.String()}
 return t
}
// A dedicated loopback origin prevents YouTube scripts from reading privileged
// application UI or its local API key. It has no tokens, configuration or queue API.
//go:embed youtube.html
var youtubeHTML string
var youtubeOrigin string
func startYouTubeBridge()string{
 l,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return ""}
 origin:="http://"+l.Addr().String();parent:="http://127.0.0.1:"+port
 srv:=&http.Server{ReadHeaderTimeout:5*time.Second,Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Host!=l.Addr().String()||r.Method!="GET"||r.URL.Path!="/"||!ytIDRE.MatchString(r.URL.Query().Get("video")){http.NotFound(w,r);return}
  w.Header().Set("Content-Type","text/html; charset=utf-8");w.Header().Set("Cache-Control","no-store");w.Header().Set("Referrer-Policy","strict-origin-when-cross-origin");w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Content-Security-Policy",fmt.Sprintf("frame-ancestors %s; default-src 'none'; script-src 'unsafe-inline' https://www.youtube.com https://s.ytimg.com; style-src 'unsafe-inline'; frame-src https://www.youtube.com https://www.youtube-nocookie.com; connect-src https://www.youtube.com",parent))
  io.WriteString(w,strings.ReplaceAll(youtubeHTML,"__PARENT_ORIGIN__",parent))
 })}
 go srv.Serve(l);return origin
}
