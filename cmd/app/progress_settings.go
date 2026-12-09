package main
type ProgressSettings struct {
 ProgressMode,ProgressColor,ProgressTrackColor string
 ProgressHeight int
 ShowTime bool
 TimeMode string
 TimeSize int
 TimeColor string
 ProgressRadius int
 FillOpacity int
 ProgressReverse bool
 SmoothProgress bool
}
func defaultProgress(color string)ProgressSettings{return ProgressSettings{ProgressMode:"bar",ProgressColor:color,ProgressTrackColor:"#454653",ProgressHeight:5,ShowTime:true,TimeMode:"both",TimeSize:12,TimeColor:"#d4d4d8",ProgressRadius:20,FillOpacity:22,ProgressReverse:false,SmoothProgress:true}}
func validProgress(s ProgressSettings)bool{return widgetChoice(s.TimeMode,"both","remaining","percent","elapsed")&&s.TimeSize>=8&&s.TimeSize<=24&&overlayHex.MatchString(s.TimeColor)&&s.ProgressRadius>=0&&s.ProgressRadius<=20&&s.FillOpacity>=0&&s.FillOpacity<=100&&(s.ProgressMode=="bar"||s.ProgressMode=="fill"||s.ProgressMode=="off")&&overlayHex.MatchString(s.ProgressColor)&&overlayHex.MatchString(s.ProgressTrackColor)&&s.ProgressHeight>=2&&s.ProgressHeight<=12}
