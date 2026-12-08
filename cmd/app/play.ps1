# Operate only on the official desktop client's accessibility tree. No global input.
param([string]$Encoded)
$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
$target=[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($Encoded)) | ConvertFrom-Json
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$walker=[Windows.Automation.TreeWalker]::RawViewWalker
function Norm([string]$s){(($s.Trim() -replace '\s+',' ').ToLowerInvariant()).Replace('ё','е')}
function Nodes($root){$root.FindAll([Windows.Automation.TreeScope]::Descendants,[Windows.Automation.Condition]::TrueCondition)}
function Key($el){$el.GetRuntimeId() -join ','}
function Name($el){Norm $el.Current.Name}
function IsTitle($el){$n=Name $el; $n -eq $title -or $n -eq ('трек '+$title) -or $n -eq ('track '+$title)}
function HasArtist($nodes){
 foreach($a in $artists){
  $ok=$false
  foreach($n in $nodes){$s=Name $n;if($s -eq $a -or $s -eq ('артист '+$a) -or $s -eq ('исполнитель '+$a) -or $s -eq ('artist '+$a) -or $s -eq $artist){$ok=$true;break}}
  if(!$ok){return $false}
 }
 return $true
}
function IsMenu($el){
 $n=Name $el
 $n -match '^(контекстное меню( трека)?|открыть контекстное меню( трека)?|еще( действия)?|дополнительные действия|меню трека|действия с треком|more( options| actions)?|context menu|\.\.\.|…)[: ]*$'
}
function IsQueue($el){(Name $el) -match '^(добавить в (конец )?очередь( воспроизведения)?|add to (the )?(end of (the )?)?queue)$'}
function Invoke-Element($el,[bool]$allowExpand){
 if(!$el.Current.IsEnabled){return $false}
 $p=$null
 if($el.TryGetCurrentPattern([Windows.Automation.InvokePattern]::Pattern,[ref]$p)){$p.Invoke();return $true}
 if($allowExpand -and $el.TryGetCurrentPattern([Windows.Automation.ExpandCollapsePattern]::Pattern,[ref]$p)){$p.Expand();return $true}
 # Chromium sometimes exposes the accessible default action instead of Invoke.
 $legacy='System.Windows.Automation.LegacyIAccessiblePattern' -as [type]
 if($legacy){
  $legacyPattern=$legacy.GetField('Pattern').GetValue($null)
  if($el.TryGetCurrentPattern($legacyPattern,[ref]$p)){
   if($p.Current.DefaultAction){$p.DoDefaultAction();return $true}
  }
 }
 return $false
}
function Roots {
 foreach($proc in Get-Process -ErrorAction SilentlyContinue){
  try {if($proc.MainWindowHandle -and $proc.Path -eq $target.Exe){[Windows.Automation.AutomationElement]::FromHandle($proc.MainWindowHandle)}}catch{}
 }
}
function Log([string]$s){[Console]::WriteLine($s)}
$title=Norm $target.Title;$artist=Norm $target.Artist
$artists=@($target.ArtistNames | ForEach-Object {Norm $_} | Where-Object {$_})
if(!$artists.Count){$artists=@($artist)}
$album=Norm $target.Album
$menuOpened=$false;$rootSeen=$false;$treeSeen=$false;$titleSeen=$false;$ambiguous=$false;$before=@{}
try {
 for($i=0;$i -lt 18;$i++){
  Start-Sleep -Milliseconds 850
  foreach($root in @(Roots)){
   $rootSeen=$true
   $all=@(Nodes $root);if($all.Count -gt 3){$treeSeen=$true}
   # Album pages may omit the artist from every individual track row.
   # Only use album-level evidence when the expected album heading and artists match.
   $albumOK=$false
   if($album){
    $heads=@($all|Where-Object{(Name $_) -eq $album -and ($_.Current.ControlType -eq [Windows.Automation.ControlType]::Header -or ($_.Current.LocalizedControlType -match 'heading|заголовок'))})
    $albumOK=($heads.Count -eq 1 -and (HasArtist $all))
   }
   $found=@{}
   foreach($el in $all){
    if(!(IsTitle $el)){continue};$titleSeen=$true
    $parent=$el
    for($level=0;$level -lt 10;$level++){
     $parent=$walker.GetParent($parent)
     if(!$parent -or $parent.Current.ControlType -eq [Windows.Automation.ControlType]::Window -or $parent.Current.ControlType -eq [Windows.Automation.ControlType]::Document){break}
     $nodes=@(Nodes $parent);if($nodes.Count -gt 100){break}
     $buttons=@($nodes|Where-Object{ (IsMenu $_) -and $_.Current.IsEnabled })
     if($buttons.Count -gt 1){break}
     if($buttons.Count -ne 1){continue}
     $localArtist=HasArtist $nodes
     # Require a track link (not album heading) for the album-only fallback.
     $trackLink=($el.Current.ControlType -eq [Windows.Automation.ControlType]::Hyperlink -and ((Name $el) -eq ('трек '+$title) -or (Name $el) -eq ('track '+$title)))
     if(!$localArtist -and !($albumOK -and $trackLink)){continue}
     $b=$buttons[0];$found[(Key $b)]=$b;break
    }
   }
   if($found.Count -gt 1){$ambiguous=$true;continue}
   if($found.Count -ne 1){continue}
   $button=@($found.Values)[0]
   if($button.Current.IsOffscreen){
    $p=$null
    if($button.TryGetCurrentPattern([Windows.Automation.ScrollItemPattern]::Pattern,[ref]$p)){$p.ScrollIntoView()}
   }
   # Never click an unrelated queue action that was already open before our menu.
   $before=@{};foreach($n in $all){if((IsQueue $n) -and !$n.Current.IsOffscreen){$before[(Key $n)]=$true}}
   if(Invoke-Element $button $true){$menuOpened=$true;Log 'MENU_OPENED';break}
  }
  if($menuOpened){break}
 }
 if(!$menuOpened){
  if(!$rootSeen){Log 'NO_WINDOW';exit 10}
  if(!$treeSeen){Log 'NO_TREE';exit 11}
  if(!$titleSeen){Log 'NO_TITLE';exit 12}
  if($ambiguous){Log 'AMBIGUOUS';exit 13}
  Log 'NO_TRACK_MENU';exit 14
 }
 $disabled=$false
 for($i=0;$i -lt 15;$i++){
  Start-Sleep -Milliseconds 400
  foreach($root in @(Roots)){
   $items=@(Nodes $root | Where-Object{ (IsQueue $_) -and !$_.Current.IsOffscreen -and !$before.ContainsKey((Key $_)) })
   if($items.Count -ne 1){continue}
   if(!$items[0].Current.IsEnabled){$disabled=$true;continue}
   # From this point an exception may mean the action actually ran. Do not retry automatically.
   Log 'INVOKING_QUEUE'
   if(Invoke-Element $items[0] $false){Log 'ACTION_SENT';exit 0}
   Log 'NO_ACTION_PATTERN';exit 17
  }
 }
 if($disabled){Log 'QUEUE_DISABLED';exit 16}
 Log 'QUEUE_ABSENT';exit 15
}catch{Log ('UI_ERROR: '+$_.Exception.Message);exit 20}
