package main
func youtubeFailureReason(code string)string{
 switch code{
 case "2":return "Ошибка: YouTube (2) — неверный параметр видео"
 case "5":return "Ошибка: YouTube (5) — сбой HTML5-плеера"
 case "100":return "Ошибка: YouTube (100) — видео удалено, закрыто или недоступно"
 case "101","150":return "Ошибка: YouTube ("+code+") — встраивание запрещено владельцем или сервисом"
 case "153":return "Ошибка: YouTube (153) — отсутствует идентификация встроенного плеера"
 case "timeout":return "Ошибка: YouTube — превышено время загрузки плеера"
 case "api":return "Ошибка: YouTube — не удалось загрузить API"
 case "duration":return "Ошибка: YouTube — видео длиннее 15 минут"
 default:return "Ошибка: YouTube — встроенное видео недоступно (код не получен)"
 }
}
