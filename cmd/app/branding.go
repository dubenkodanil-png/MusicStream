package main
import("os";"path/filepath")
// Preserve DPAPI tokens, the existing Edge profile, queue and settings without
// moving a live browser profile or requiring users to sign in again.
func musicDataDir(base string)string{
 current:=filepath.Join(base,"MusicStream")
 legacy:=filepath.Join(base,"YandexMusicStream")
 if _,e:=os.Stat(filepath.Join(current,"state.json"));e==nil{return current}
 if _,e:=os.Stat(filepath.Join(legacy,"state.json"));e==nil{return legacy}
 return current
}
