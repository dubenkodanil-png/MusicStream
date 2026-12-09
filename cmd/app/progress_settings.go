package main
type ProgressSettings struct {
 ProgressMode,ProgressColor,ProgressTrackColor string
 ProgressHeight int
 ShowTime bool
}
func defaultProgress(color string)ProgressSettings{return ProgressSettings{ProgressMode:"bar",ProgressColor:color,ProgressTrackColor:"#454653",ProgressHeight:5,ShowTime:true}}
func validProgress(s ProgressSettings)bool{return (s.ProgressMode=="bar"||s.ProgressMode=="fill"||s.ProgressMode=="off")&&overlayHex.MatchString(s.ProgressColor)&&overlayHex.MatchString(s.ProgressTrackColor)&&s.ProgressHeight>=2&&s.ProgressHeight<=12}
