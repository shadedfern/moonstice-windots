param(
    [Parameter(Mandatory)]
    [ValidateSet('ToggleMaximize', 'Close', 'Probe')]
    [string]$Action
)

$ErrorActionPreference = 'Stop'
Add-Type @"
using System;
using System.Runtime.InteropServices;

public static class MoonsticeWindowAction {
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern IntPtr GetShellWindow();
    [DllImport("user32.dll")] public static extern bool IsZoomed(IntPtr window);
    [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr window, int command);
    [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr window, uint message, IntPtr command, IntPtr data);
}
"@

$window = [MoonsticeWindowAction]::GetForegroundWindow()
if ($Action -eq 'Probe') {
    [pscustomobject]@{ HasForegroundWindow = ($window -ne [IntPtr]::Zero); Maximized = [MoonsticeWindowAction]::IsZoomed($window) }
    return
}
if ($window -eq [IntPtr]::Zero -or $window -eq [MoonsticeWindowAction]::GetShellWindow()) { return }

if ($Action -eq 'Close') {
    $null = [MoonsticeWindowAction]::PostMessage($window, 0x0112, [IntPtr]0xF060, [IntPtr]::Zero)
    return
}
$command = if ([MoonsticeWindowAction]::IsZoomed($window)) { 9 } else { 3 }
$null = [MoonsticeWindowAction]::ShowWindowAsync($window, $command)