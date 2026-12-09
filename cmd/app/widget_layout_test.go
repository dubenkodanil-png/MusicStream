package main
import("encoding/json";"strings";"testing";"net/http/httptest")
func TestWidgetLayout320(t *testing.T){
 oldCfg,oldDir,oldQueue,oldSeen:=cfg,dir,queue,seen
 defer func(){cfg,dir,queue,seen=oldCfg,oldDir,oldQueue,oldSeen}()
 dir=t.TempDir();cfg=Config{};queue=nil;seen=map[string]bool{}
 o,y:=defaultOverlay(),defaultYouTubeWidget()
 if !validOverlay(o)||!validYouTubeWidget(y){t.Fatal("old defaults invalid")}
 layer:=WidgetLayer{Kind:"title",Text:"",Color:"#ffffff",Background:"#141520",BorderColor:"#ffffff",Font:"Arial",Align:"left",Fit:"cover",X:8,Y:10,W:200,H:40,FontSize:22,Opacity:100}
 layout:=WidgetLayout{Enabled:true,Width:640,Height:120}
 layout.Layers[0]=layer
 o.Layout=layout;y.Layout=layout;y.Volume=0;y.Opacity=0;o.SecondarySize=24
 if e:=saveOverlayLocked(o);e!=nil{t.Fatal(e)}
 if e:=saveYouTubeWidgetLocked(y);e!=nil{t.Fatal(e)}
 cfg=Config{};load()
 if overlaySettingsLocked()!=o||youtubeWidgetLocked()!=y{t.Fatal("layout or legacy values lost")}
 bad:=layout;bad.Layers[0].X=600
 if validWidgetLayout(bad,false){t.Fatal("outside canvas")}
 bad=layout;bad.Layers[0].Kind="script"
 if validWidgetLayout(bad,false){t.Fatal("unsafe kind")}
 bad=layout;bad.Layers[0].Kind="cover"
 if !validWidgetLayout(bad,false)||validWidgetLayout(bad,true){t.Fatal("cover restriction")}
 bad=layout;bad.Layers[0].Color="url(https://example.com)"
 if validWidgetLayout(bad,false){t.Fatal("unsafe color")}
 var legacy OverlaySettings
 raw,_:=json.Marshal(defaultOverlay())
 var old map[string]any;_ = json.Unmarshal(raw,&old);delete(old,"Layout")
 raw,_=json.Marshal(old)
 if e:=json.Unmarshal(raw,&legacy);e!=nil||legacy!=defaultOverlay(){t.Fatal("legacy migration",e)}
 for _,id:=range []string{"overlayDesigner","youtubeDesigner"}{if strings.Count(ui,"id=\""+id+"\"")!=1{t.Fatal(id)}}
 if !strings.Contains(ui,"c.Layout=overlayDesigner.read()")||!strings.Contains(ui,"c.Layout=youtubeDesigner.read()"){t.Fatal("save missing")}
 for _,page:=range []string{overlay,obsPlayerHTML}{if !strings.Contains(page,"WidgetDesigner.render(")||!strings.Contains(page,"/widget-designer.js"){t.Fatal("renderer missing")}}
 w:=httptest.NewRecorder();widgetDesignerScript(w,httptest.NewRequest("GET","/widget-designer.js",nil))
 if w.Code!=200||!strings.Contains(w.Body.String(),"window.WidgetDesigner="){t.Fatal("script route")}
}
