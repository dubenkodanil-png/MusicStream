package main
import("net/http";_ "embed")
//go:embed stream_widgets.html
var streamWidgetsHTML string
func streamWidgetPage(w http.ResponseWriter,r *http.Request){
 if r.Host!="127.0.0.1:"+port{http.Error(w,"Forbidden",403);return};html(w,streamWidgetsHTML)
}
