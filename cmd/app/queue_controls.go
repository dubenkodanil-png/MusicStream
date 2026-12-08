package main
import "fmt"

// Preserve the currently claimed order; keep redemption IDs to prevent redelivery.
func clearQueueLocked() error {
 old:=queue
 next:=make([]Order,0,1)
 for _,o:=range old {if o.ID==playback.ID || o.Status==statusSending {next=append(next,o)}}
 queue=next
 if err:=saveChecked();err!=nil{queue=old;return fmt.Errorf("Не удалось сохранить очередь: %w",err)}
 return nil
}

// Explicit updates are allowed when stopped or confirmed paused, not buffering.
func manualUpdateAllowedLocked()bool{
 if updating{return false}
 if playback.ID!="" && (!playback.Paused || track.Playing){return false}
 for _,o:=range queue{if o.Status==statusSending{return false};if o.Status==statusResolving && o.ID!=playback.ID{return false}}
 return true
}
func prepareManualUpdateLocked()error{
 if !manualUpdateAllowedLocked(){return fmt.Errorf("Поставьте плеер на паузу")}
 oldQueue,oldPlayback,oldTrack,oldStatus:=queue,playback,track,mediaStatus
 queue=append([]Order{},queue...)
 if playback.ID!=""{
  for i:=range queue{if queue[i].ID==playback.ID{queue[i].Status=statusWaiting;break}}
  playback=PlayerSession{};track=Track{};mediaStatus="Плеер остановлен для обновления"
 }
 if err:=saveChecked();err!=nil{queue,playback,track,mediaStatus=oldQueue,oldPlayback,oldTrack,oldStatus;return fmt.Errorf("Не удалось сохранить очередь: %w",err)}
 return nil
}
