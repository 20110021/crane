# Opens Crane as a user does and takes screenshots, in screens.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
Add-Type -Namespace Win -Name Api -MemberDefinition @'
[DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
[DllImport("user32.dll")] public static extern bool SystemParametersInfo(uint a, uint n, IntPtr p, uint f);
[DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
[DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
[DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
[DllImport("user32.dll")] public static extern void mouse_event(uint f, uint x, uint y, uint d, UIntPtr e);
[DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
public struct RECT { public int Left, Top, Right, Bottom; }
'@
[Win.Api]::SetProcessDPIAware() | Out-Null
# Windows Server has animations off.
[Win.Api]::SystemParametersInfo(0x1043, 0, [IntPtr]1, 3) | Out-Null
New-Item -ItemType Directory -Force screens | Out-Null
# A new Windows 11 machine asks for privacy settings over the whole screen.
$oobe = 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\OOBE'
New-Item -Force $oobe | Out-Null
Set-ItemProperty $oobe DisablePrivacyExperience 1 -Type DWord
foreach ($i in 1..5) {
    $asks = Get-Process WWAHost, CloudExperienceHost*, UserOOBEBroker -ErrorAction SilentlyContinue
    if ($asks) { Write-Host "closing: $($asks.Name -join ', ')"; $asks | Stop-Process -Force -ErrorAction SilentlyContinue }
    Start-Sleep 1
}
try { Set-DisplayResolution -Width 1920 -Height 1080 -Force } catch { Write-Host "resolution: $_" }
Start-Sleep 2

$exe = (Get-ChildItem -Recurse build -Filter Crane.exe | Select-Object -First 1).FullName
Write-Host "exe: $exe"
$file = Join-Path $env:TEMP 'sample.md'
Copy-Item .github/windows/sample.md $file -Force

function Shot($name) {
    $b = [Windows.Forms.Screen]::PrimaryScreen.Bounds
    $bmp = New-Object Drawing.Bitmap $b.Width, $b.Height
    $g = [Drawing.Graphics]::FromImage($bmp)
    $g.CopyFromScreen($b.Location, [Drawing.Point]::Empty, $b.Size)
    $bmp.Save((Join-Path (Resolve-Path screens) "$name.png"), [Drawing.Imaging.ImageFormat]::Png)
    $g.Dispose(); $bmp.Dispose()
    Write-Host "shot: $name"
}

function Open($shot, $path) {
    $err = Join-Path (Resolve-Path screens) "$shot.log"
    $start = @{ FilePath = $exe; PassThru = $true; RedirectStandardError = $err }
    if ($path) { $start.ArgumentList = "`"$path`"" }
    $script:app = Start-Process @start
    foreach ($i in 1..40) {
        Start-Sleep -Milliseconds 250
        $app.Refresh()
        if ($app.HasExited) { Write-Host "$shot`: exited with $($app.ExitCode)"; Get-Content $err; return $false }
        if ($app.MainWindowHandle -ne 0) { break }
    }
    Start-Sleep 2
    $app.Refresh()
    [Win.Api]::SetForegroundWindow($app.MainWindowHandle) | Out-Null
    $r = New-Object Win.Api+RECT
    [Win.Api]::GetWindowRect($app.MainWindowHandle, [ref]$r) | Out-Null
    $script:rect = $r
    if ([Win.Api]::GetForegroundWindow() -ne $app.MainWindowHandle) {
        Write-Host "$shot`: another window is in front"
        Get-Process | Where-Object MainWindowTitle | Format-Table Name, MainWindowTitle -AutoSize
    }
    Write-Host "$shot`: window '$($app.MainWindowTitle)' $($r.Left),$($r.Top) to $($r.Right),$($r.Bottom), $([int]($app.WorkingSet64/1MB)) MB"
    return $true
}

function Keys($keys) { [Windows.Forms.SendKeys]::SendWait($keys); Start-Sleep -Milliseconds 700 }
function Click($x, $y) {
    [Win.Api]::SetCursorPos($rect.Left + $x, $rect.Top + $y) | Out-Null
    foreach ($f in 2, 4) { Start-Sleep -Milliseconds 60; [Win.Api]::mouse_event($f, 0, 0, 0, [UIntPtr]::Zero) }
    Start-Sleep -Milliseconds 700
}
function Stop-App { if (-not $app.HasExited) { $app.Kill(); $app.WaitForExit() } }

if (Open '01-document' $file) {
    Shot '01-document'
    Keys '%'; Shot '02-menu-alt'
    Keys '{DOWN}'; Shot '03-menu-open'
    Keys '{ESC}'; Keys '{ESC}'
    # The button of the title bar: opens the menus, and closes them again.
    Click 24 22; Shot '03b-button'
    Keys '{DOWN}{DOWN}{RIGHT}'; Shot '03c-button-edit'
    Keys '{ESC}{ESC}'
    Click 24 22; Click 24 22; Shot '03d-button-closed'
    # The File menu, and its item that asks for a newer version.
    Click 24 22; Keys '{DOWN}{RIGHT}'; Shot '03e-button-file'
    Keys '{UP}{UP}{ENTER}'; Start-Sleep 3; Shot '03f-updates'
    Start-Sleep 3
    Keys '^f'; Shot '04-find'
    Keys '{ESC}'
    # Into the first paragraph, writing until the title bar has faded.
    Keys '^{HOME}'; Keys '{DOWN}{DOWN}{END}'
    foreach ($i in 1..12) { [Windows.Forms.SendKeys]::SendWait('a'); Start-Sleep -Milliseconds 150 }
    Start-Sleep 1; Shot '05-writing'
    [Win.Api]::SetCursorPos($rect.Left + 200, $rect.Top + 200) | Out-Null
    [Win.Api]::mouse_event(1, 20, 20, 0, [UIntPtr]::Zero)
    Start-Sleep 1; Shot '06-pointer-moved'
    Keys '^{END}'; Start-Sleep 1; Shot '07-end'
    $app.CloseMainWindow() | Out-Null
    Start-Sleep 2; Shot '08-close-unsaved'
    Stop-App
}
# The Open dialog lists text files beside Markdown ones.
Set-Content -Path sample.txt -Value 'text'
if (Open '09-empty' $null) { Shot '09-empty'; Keys '^o'; Start-Sleep 2; Shot '10-open-dialog'; Stop-App }

# What was typed right before the window closes is in the file.
if (Open '12-close-at-once' $file) {
    Keys '^{END}'
    [Windows.Forms.SendKeys]::SendWait('zyx')
    $app.CloseMainWindow() | Out-Null
    $exited = $app.WaitForExit(10000)
    $kept = (Get-Content -Raw -Encoding UTF8 $file).Contains('zyx')
    Write-Host "close at once: exited $exited, kept $kept"
    if (-not $kept) { $script:failed = $true }
    Stop-App
}

# The installer installs an app that opens.
$setup = (Get-ChildItem -Recurse build -Filter '*-setup-*.exe' | Select-Object -First 1).FullName
$p = Start-Process -FilePath $setup -ArgumentList '/S' -PassThru -Wait
$places = "$env:LOCALAPPDATA\Programs", $env:LOCALAPPDATA, $env:ProgramFiles
$installed = Get-ChildItem -Path $places -Recurse -Depth 2 -Filter Crane.exe -ErrorAction SilentlyContinue | Select-Object -First 1
Write-Host "installer: exit $($p.ExitCode), installed $($installed.FullName)"
if ($installed) {
    Get-ChildItem -Recurse $installed.DirectoryName | Select-Object Length, FullName | Format-Table -AutoSize -Wrap
    $exe = $installed.FullName
    if (Open '13-installed' $file) { Shot '13-installed'; Stop-App } else { $failed = $true }
} else { $failed = $true }

# So does the app from the archive.
$zip = (Get-ChildItem build -Filter '*-windows-*.zip' | Select-Object -First 1).FullName
$dir = Join-Path $env:TEMP 'crane-archive'
Expand-Archive -Path $zip -DestinationPath $dir -Force
Get-ChildItem -Recurse $dir | Select-Object Length, FullName | Format-Table -AutoSize -Wrap
$exe = Join-Path $dir 'Crane.exe'
if (Open '14-archive' $file) { Shot '14-archive'; Stop-App } else { $failed = $true }

$theme = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize'
if (-not (Test-Path $theme)) { New-Item -Force $theme | Out-Null }
Set-ItemProperty $theme AppsUseLightTheme 0 -Type DWord
if (Open '11-dark' $file) { Shot '11-dark'; Stop-App }
if ($failed) { throw 'see above' }
