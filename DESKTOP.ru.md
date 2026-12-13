# Рабочий стол Moonstice

Откройте PowerShell в корне распакованного архива рабочего стола или клона. Сначала сохраните исходные файлы. Ниже описана ручная установка. Если компонент уже установлен через Setup, пропустите копирование его файлов. Для YASB достаточно установить шрифты и перезагрузить панель. Для Terminal объедините настройки, для Starship подключите профиль.

[Windows](#windows) · [YASB](#yasb) · [Windhawk](#windhawk) · [Terminal](#windows-terminal) · [Клавиши](#сочетания-клавиш) · [Откат](#откат)

[Moonstice](README.ru.md) · [Установщик](installer/README.ru.md) · [EN](DESKTOP.md)

## Windows

В меню **Параметры → Персонализация → Цвета** выберите тёмный режим и включите эффекты прозрачности. В разделе **Фон** установите [Moonlight.jpg](wallpaper/Moonlight.jpg). Первоисточник и условия распространения этих обоев не подтверждены.

## YASB

Установите [YASB](https://github.com/amnweb/yasb/releases) и [JetBrainsMono Nerd Font Propo](https://www.nerdfonts.com/font-downloads). Для значков также нужен системный Segoe Fluent Icons. Запустите установщик панели.

```powershell
.\yasb\Install.ps1
```

Скрипт сохраняет копии заменяемых файлов в `moonstice-backup-*`, переносит три файла в `%USERPROFILE%\.config\yasb` и подставляет путь к скрипту батареи. Запустите YASB или перезагрузите его из трея. Проверьте часы, заголовок окна, визуализатор при воспроизведении музыки и центр управления справа.

## Windhawk

1. Установите [Windhawk](https://windhawk.net/) и выберите моды по [списку](windhawk/mods.json). Применяйте по одному.
2. В **Advanced → Mod settings** нажмите **Load** и сохраните текущие значения отдельно. Вставьте весь соответствующий JSON из [windhawk](windhawk/), включая фигурные скобки, и сохраните. Поле **Settings → Textual mode** ожидает YAML.
3. Если JSON не принимается, настройте мод через **Settings**. Для Taskbar Styler выберите **FrostyGlass**, для Translucent Windows — **Acrylic (SystemBackdrop)**. В правиле `explorer.exe` отключите **Windows theme custom rendering** и **Windows theme accent colorizer**, оставьте **Background effects → Default**.
4. Откройте новое окно Проводника. В **Вид → Показать** сверьте компактный режим, расширения и скрытые элементы с [настройками Windows](windows/preferences.json).

File Explorer Styler и Taskbar Background Helper в эталонной конфигурации выключены. Значки Catppuccin Lavender поставляются отдельно с необязательным модом Icon Resource Redirect.

## Windows Terminal

Установите [Windows Terminal](https://github.com/microsoft/terminal), [PowerShell 7](https://github.com/PowerShell/PowerShell) и обычный **JetBrainsMono Nerd Font**. Сохраните копию настроек через **Параметры → Открыть JSON-файл**.

- Чтобы сохранить свои профили, объедините [appearance.json](terminal/appearance.json) с настройками. Сопоставьте профили по `guid`, схемы и темы по имени. Перенесите общие настройки темы и вкладок. При обновлении старого пресета удалите его значения `colorScheme`, `useAcrylic`, `opacity` и `padding` из `profiles.defaults` после объединения.
- Для полного повторения конфигурации используйте [settings.json](terminal/settings.json). Он заменяет и профили, и клавиатурные привязки.

Обычный PowerShell использует акрил с непрозрачностью 78%. Профиль **PowerShell (Admin)** запускает PowerShell 7 с повышенными правами, непрозрачным фоном и схемой Campbell. Запуск обычного профиля с повышенными правами сохраняет его оформление.

Установите [Starship](https://starship.rs/) и проверьте доступность `starship.exe` через `PATH`. Скопируйте [starship.toml](terminal/starship.toml) в `%USERPROFILE%\.config\starship.toml` или по пути из `STARSHIP_CONFIG`. Замените прежнюю инициализацию в `$PROFILE` блоком PowerShell ниже. Он пропускает повышенные сеансы. Для Windows PowerShell 5.1 повторите в его профиле. Откройте новую вкладку.

```powershell
$moonsticePrincipal = [Security.Principal.WindowsPrincipal]::new(
    [Security.Principal.WindowsIdentity]::GetCurrent()
)
if ($env:TERM -ne 'dumb' -and -not $moonsticePrincipal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    $starship = Get-Command starship.exe -CommandType Application -ErrorAction SilentlyContinue
    if ($starship) {
        $init = & $starship.Source init powershell
        if ($LASTEXITCODE -eq 0 -and $init) {
            Invoke-Expression ($init -join [Environment]::NewLine)
        }
    }
}
```

Для вывода информации о системе установите [Winfetch](https://github.com/lptstr/winfetch), скопируйте [winfetch.ps1](terminal/winfetch.ps1) в `%USERPROFILE%\.config\winfetch\config.ps1` и выполните `winfetch`.

## Сочетания клавиш

Установите [whkd](https://github.com/LGUG2Z/whkd) версии 0.2.10 или новее. Скопируйте [whkdrc](hotkeys/whkdrc) и [window-action.ps1](hotkeys/window-action.ps1) в `%USERPROFILE%\.config\moonstice-hotkeys`. Если уже используете whkd, перенесите привязки в текущий файл с учётом синтаксиса `.shell cmd`. Для отдельного запуска выполните команду ниже.

```powershell
whkd --config (Join-Path $env:USERPROFILE '.config\moonstice-hotkeys\whkdrc')
```

Пока работает whkd, `Win+D` разворачивает окно или возвращает прежний размер, `Win+Q` закрывает окно, `Win+W` запускает Edge, `Win+Enter` открывает новое окно терминала.

## Откат

- **Приложения** — следуйте [инструкции для нужной темы](apps/README.ru.md).
- **Windows и Windhawk** — верните прежние обои, режим, прозрачность, параметры и состояние модов. Откройте новое окно Проводника.
- **YASB** — восстановите файлы из резервной копии и перезапустите панель. При чистой установке закройте YASB и удалите три установленных файла.
- **Терминал** — восстановите настройки Terminal, Starship и Winfetch и верните прежний блок инициализации в профиле.
- **whkd** — нажмите `Ctrl+C` в окне отдельного процесса или восстановите свои привязки и перезапустите whkd.
