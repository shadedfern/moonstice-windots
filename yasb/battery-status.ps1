$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)

function Format-BatteryMinutes([double]$Minutes) {
    if ($Minutes -lt 1) { return '< 1 мин' }
    $rounded = [int][Math]::Round($Minutes)
    if ($rounded -lt 60) { return "$rounded мин" }
    '{0} ч {1:00} мин' -f [math]::Floor($rounded / 60), ($rounded % 60)
}

function Get-BatteryReading($Battery, $Status, [double]$FullCapacity = 0, $Power = $null) {
    $percent = if ($null -ne $Power -and $Power.Percent -le 100) {
        [int]$Power.Percent
    } elseif ($null -ne $Battery.EstimatedChargeRemaining -and $Battery.EstimatedChargeRemaining -in (0..100)) {
        [int]$Battery.EstimatedChargeRemaining
    }
    if ($null -eq $percent -or ($null -ne $Power -and $Power.Flags -ne 255 -and ($Power.Flags -band 128))) {
        return @{icon = [string][char]0xf244; icon_color = '#FFFFFF'; percent = '—'; detail = 'nothing'}
    }
    $plugged = if ($null -ne $Power -and $Power.AC -in 0,1) { $Power.AC -eq 1 }
        elseif ($null -ne $Status) { $Status.PowerOnline }
        else { $Battery.BatteryStatus -in 2,3,6,7,8,9,11 }
    $charging = $plugged -and $(if ($null -ne $Power -and $Power.Flags -ne 255) { ($Power.Flags -band 8) -ne 0 }
        elseif ($null -ne $Status) { $Status.Charging }
        else { $Battery.BatteryStatus -in 6,7,8,9 })
    $glyph = if ($percent -le 10) { 0xf244 } elseif ($percent -le 25) { 0xf243 } elseif ($percent -le 75) { 0xf242 } elseif ($percent -lt 100) { 0xf241 } else { 0xf240 }
    $icon = [string][char]$glyph
    $activelyCharging = $charging -and $percent -lt 100
    if ($activelyCharging) { $icon = [string][char]0xf0e7 }
    elseif ($plugged -and $percent -lt 100) { $icon = [string][char]0xf1e6 }
    $iconColor = if ($activelyCharging) { '#9BD3AA' }
        elseif ($Power.Saver -eq 1) { '#FFB365' }
        else { '#FFFFFF' }

    if ($plugged -and $percent -ge 100) {
        $detail = 'заряжена'
    } elseif ($plugged -and $charging) {
        $rate = [double]$Status.ChargeRate
        $remaining = [double]$Status.RemainingCapacity
        $minutes = [double]$Battery.TimeToFullCharge
        if ($rate -gt 0 -and $rate -lt [uint32]::MaxValue -and $FullCapacity -gt $remaining -and $remaining -gt 0) {
            $minutes = 60 * ($FullCapacity - $remaining) / $rate
        }
        $detail = if ($minutes -gt 0 -and $minutes -lt 1440) {
            '≈ ' + (Format-BatteryMinutes $minutes) + ' до заряда'
        } else { 'заряжается, расчёт…' }
    } elseif ($plugged) {
        $detail = 'от сети, зарядка на паузе'
    } else {
        $minutes = if ($null -ne $Power -and $Power.Lifetime -lt [uint32]::MaxValue) {
            [double]$Power.Lifetime / 60
        } else { [double]$Battery.EstimatedRunTime }
        $rate = [double]$Status.DischargeRate
        if (($minutes -le 0 -or $minutes -ge 1440) -and $rate -gt 0 -and $rate -lt [uint32]::MaxValue) {
            $minutes = 60 * [double]$Status.RemainingCapacity / $rate
        }
        $detail = if ($minutes -gt 0 -and $minutes -lt 1440) {
            '≈ ' + (Format-BatteryMinutes $minutes) + ' до разряда'
        } else { 'до разряда: расчёт…' }
    }
    @{icon = $icon; icon_color = $iconColor; percent = "$percent%"; detail = $detail}
}

$battery = Get-CimInstance Win32_Battery -ErrorAction SilentlyContinue | Select-Object -First 1
$status = Get-CimInstance -Namespace root/wmi -ClassName BatteryStatus -ErrorAction SilentlyContinue | Where-Object Active | Select-Object -First 1
$fullCapacity = 0
if ($status -and $status.Charging) {
    $capacityInfo = Get-CimInstance -Namespace root/wmi -ClassName BatteryFullChargedCapacity -ErrorAction SilentlyContinue |
        Where-Object InstanceName -EQ $status.InstanceName | Select-Object -First 1
    $fullCapacity = [double]$capacityInfo.FullChargedCapacity
}
Add-Type -TypeDefinition @'
using System.Runtime.InteropServices;
public static class YasbBatteryPower {
 [StructLayout(LayoutKind.Sequential)]
 public struct Status {
  public byte AC, Flags, Percent, Saver;
  public uint Lifetime, FullLifetime;
 }
 [DllImport("kernel32.dll")]
 public static extern bool GetSystemPowerStatus(out Status status);
}
'@
$power = New-Object 'YasbBatteryPower+Status'
if (-not [YasbBatteryPower]::GetSystemPowerStatus([ref]$power)) { $power = $null }
Get-BatteryReading $battery $status $fullCapacity $power | ConvertTo-Json -Compress
