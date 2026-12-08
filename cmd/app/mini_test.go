package main

import ("strings";"testing";"runtime")
func TestMini231(t *testing.T){
 for _,s:=range []string{"id=\"miniToggle\"","id=\"miniActions\"","if(activeYT){changeMini(true);return}","!document.hidden&&(document.hasFocus()||(miniMode&&!miniBusy))","if(miniMode||miniBusy||Date.now()<suppressSizeUntil)return","if(miniMode)changeMini(false)"}{if !strings.Contains(ui,s){t.Fatal("missing",s)}}
 if !strings.Contains(youtubeHTML,"return visible&&!document.hidden&&!failed"){t.Fatal("hidden playback must remain disabled")}
 if runtime.GOOS!="windows" {if setMiniWindow(true)==nil||miniWindowActive(){t.Fatal("unsupported mini window")}}
}
