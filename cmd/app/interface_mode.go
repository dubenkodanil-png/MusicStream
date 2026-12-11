package main
import "errors"

func interfaceMode(s string)string{
 switch s{case "classic","compact","studio":return s;default:return "classic"}
}
// A separate transaction: changing presentation must not save unsaved
// reward settings, reconnect Twitch, or alter the playback session.
func saveInterfaceModeLocked(s string)error{
 if s!=interfaceMode(s){return errors.New("Неизвестный вариант интерфейса")}
 old:=cfg.InterfaceMode;cfg.InterfaceMode=s
 if e:=saveChecked();e!=nil{cfg.InterfaceMode=old;return e}
 return nil
}
