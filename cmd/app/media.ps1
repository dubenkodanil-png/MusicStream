param([int]$ParentPID)
$ErrorActionPreference='Stop'
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)
try {
 Add-Type -AssemblyName System.Runtime.WindowsRuntime
 [void][Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager,Windows.Media.Control,ContentType=WindowsRuntime]
 [void][Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties,Windows.Media.Control,ContentType=WindowsRuntime]
 $asTask = [System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.IsGenericMethod -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`1' } | Select-Object -First 1
 function Await($operation,$type) { $t=$asTask.MakeGenericMethod($type).Invoke($null,@($operation)); $t.GetAwaiter().GetResult() }
 $manager=Await ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager]::RequestAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager])
} catch { @{error=('SMTC init: '+$_.Exception.Message)} | ConvertTo-Json -Compress; [Console]::Error.WriteLine($_.ToString()); exit 1 }
$allow='^(ru\.yandex\.desktop\.music|ru\.yandex\.music|com\.yandex\.music|yandexmusic|yandex[ ._-]music|яндекс[ ._-]музыка)(\.exe|![a-z0-9._-]+)?$'
while (Get-Process -Id $ParentPID -ErrorAction SilentlyContinue) {
 try {
  $all=@($manager.GetSessions())
  $sessions=@($all | Where-Object { $_.SourceAppUserModelId -match $allow })
  $s=$sessions | Sort-Object @{Expression={if ($_.GetPlaybackInfo().PlaybackStatus.ToString() -eq 'Playing') {0} else {1}}} | Select-Object -First 1
  if ($null -eq $s) { $ids=($all | ForEach-Object {$_.SourceAppUserModelId}) -join ', '; @{title='';artist='';playing=$false;source='';error=('Яндекс Музыка не обнаружена. SMTC: '+$ids)} | ConvertTo-Json -Compress }
  else {
   $p=Await ($s.TryGetMediaPropertiesAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties]); $i=$s.GetPlaybackInfo(); $t=$s.GetTimelineProperties()
   @{title=$p.Title;artist=$p.Artist;playing=($i.PlaybackStatus.ToString() -eq 'Playing');source=$s.SourceAppUserModelId;position=[int]$t.Position.TotalSeconds;duration=[int]$t.EndTime.TotalSeconds} | ConvertTo-Json -Compress
  }
 } catch { @{title='';artist='';playing=$false;source='';error=('SMTC: '+$_.Exception.Message)} | ConvertTo-Json -Compress }
 Start-Sleep -Milliseconds 1000
}
