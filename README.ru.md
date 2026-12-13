# Moonstice для Windows 11

[EN](README.md) · [Снимки экрана](README.md#screenshots) · [Темы приложений](apps/README.ru.md) · [Откат](#откат) · [Источники](CREDITS.md) · [Think](https://github.com/shadedfern/limine-think) · [Solstice для Hyprland](https://github.com/shadedfern/solstice-dots)

Moonstice объединяет верхнюю панель YASB, плавающую панель задач, тёмный Проводник и полупрозрачный терминал. Восемь тем приложений используют ту же палитру Lunar Graphite с серебристыми акцентами.

![Рабочий стол Moonstice с верхней панелью YASB и доком FrostyGlass](screenshots/desktop.png)

Я собрал Moonstice для своего ноутбука. На другом оборудовании, при другом масштабе экрана, сборке Windows или версии модов результат может отличаться. Буду рад исправлениям, адаптациям и предложениям по документации. Открывайте issues и pull requests по [правилам проекта](CONTRIBUTING.md).

На снимках показана Windows 11 26H2 с YASB 2.0.9, Windhawk 1.7.3, Windows Terminal 1.24 и Starship 1.27. Сборка и параметры системы указаны в [preferences.json](windows/preferences.json), версии и состояние модов — в [mods.json](windhawk/mods.json). Новые темы приложений ещё предстоит проверить визуально в Windows 11.

## Быстрый старт

Выберите в [релизах](https://github.com/shadedfern/moonstice-windots/releases) **moonstice-apps.zip** для приложений или **moonstice-desktop.zip** для рабочего стола. Сверьте SHA-256 с `SHA256SUMS`, распакуйте архив полностью и запустите `.\Setup.cmd` без прав администратора. Поддерживаются x64 и ARM64.

Для проверки без установки выполните в каталоге приложений

```powershell
.\Setup.cmd install zed vesktop --dry-run
```

Уберите `--dry-run` для применения. Для обновления скачайте свежий архив и используйте `update` с теми же именами компонентов. Для отката используйте `uninstall`. Мастер сохраняет исходные файлы и останавливается при локальных изменениях. Настройки, импортированные вручную, возвращайте в приложении.

Мастер устанавливает YASB, файлы whkd и пресет Starship по выбору. Для Terminal он готовит фрагмент настроек. Windhawk и системные параметры применяются вручную.

Из клона с Go 1.25+ можно запустить тот же мастер. После публикации релиза команда `.\installer\Get-Moonstice.ps1 apps` загрузит архив приложений с проверкой SHA-256. Замените `apps` на `desktop` для рабочего стола.

[Все команды и восстановление](installer/README.md) · [Приложения](apps/README.ru.md)

## Установка

Распакуйте ZIP репозитория или клонируйте его через Git. Откройте PowerShell в корне проекта. Компоненты независимы. Перед изменениями сохраните исходные файлы и настройки.

| Компонент | Назначение |
| --- | --- |
| [Приложения](apps/README.ru.md) | Установка и откат отдельных тем |
| [Windows](#windows) | Системные цвета, прозрачность и обои |
| [YASB](#yasb) | Строка состояния, батарея и центр управления |
| [Windhawk](#windhawk) | Панель задач, меню «Пуск», уведомления и Проводник |
| [Windows Terminal](#windows-terminal) | Обычные и повышенные профили PowerShell, Starship и Winfetch |
| [Сочетания клавиш](#сочетания-клавиш) | Четыре привязки whkd |

### Приложения

[Vesktop](apps/README.ru.md#vesktop) · [Telegram](apps/README.ru.md#telegram-desktop) · [Thunderbird](apps/README.ru.md#thunderbird) · [Obsidian](apps/README.ru.md#obsidian) · [Zen](apps/README.ru.md#zen) · [Zed](apps/README.ru.md#zed) · [VS Code](apps/README.ru.md#vs-code) · [Neovim](apps/README.ru.md#neovim)

### Windows

В **Параметры → Персонализация → Цвета** выберите тёмный режим и включите эффекты прозрачности. В разделе **Фон** установите [Moonlight.jpg](wallpaper/Moonlight.jpg). Первоисточник и условия распространения этих обоев не подтверждены.

### YASB

Установите [YASB](https://github.com/amnweb/yasb/releases) и [JetBrainsMono Nerd Font Propo](https://www.nerdfonts.com/font-downloads). Для значков также нужен системный Segoe Fluent Icons. Запустите установщик панели.

```powershell
.\yasb\Install.ps1
```

Скрипт сохраняет копии заменяемых файлов в `moonstice-backup-*`, переносит три файла в `%USERPROFILE%\.config\yasb` и подставляет путь к скрипту батареи. Запустите YASB или перезагрузите его из трея. Проверьте часы, заголовок окна, визуализатор при воспроизведении музыки и центр управления справа.

### Windhawk

1. Установите [Windhawk](https://windhawk.net/) и выберите моды по [списку](windhawk/mods.json). Применяйте по одному.
2. В **Advanced → Mod settings** нажмите **Load** и сохраните текущие значения отдельно. Вставьте весь соответствующий JSON из [windhawk](windhawk/), включая фигурные скобки, и сохраните. Поле **Settings → Textual mode** ожидает YAML.
3. Если JSON не принимается, настройте мод через **Settings**. Для Taskbar Styler выберите **FrostyGlass**, для Translucent Windows — **Acrylic (SystemBackdrop)**. В правиле `explorer.exe` отключите **Windows theme custom rendering** и **Windows theme accent colorizer**, оставьте **Background effects → Default**.
4. Откройте новое окно Проводника. В **Вид → Показать** сверьте компактный режим, расширения и скрытые элементы с [настройками Windows](windows/preferences.json).

File Explorer Styler и Taskbar Background Helper в эталонной конфигурации выключены. Значки Catppuccin Lavender поставляются отдельно с необязательным модом Icon Resource Redirect.

### Windows Terminal

Установите [Windows Terminal](https://github.com/microsoft/terminal), [PowerShell 7](https://github.com/PowerShell/PowerShell) и обычный **JetBrainsMono Nerd Font**. Сохраните копию настроек через **Параметры → Открыть JSON-файл**.

- Чтобы сохранить свои профили, объедините [appearance.json](terminal/appearance.json) с настройками. Сопоставьте профили по `guid`, схемы и темы по имени. Перенесите общие настройки темы и вкладок. При обновлении старого пресета удалите его значения `colorScheme`, `useAcrylic`, `opacity` и `padding` из `profiles.defaults` после объединения.
- Для полного повторения конфигурации используйте [settings.json](terminal/settings.json). Он заменяет и профили, и клавиатурные привязки.

Обычный PowerShell использует акрил с непрозрачностью 78%. Профиль **PowerShell (Admin)** запускает PowerShell 7 с повышенными правами, непрозрачным фоном и схемой Campbell. Запуск обычного профиля с повышенными правами сохраняет его оформление.

Установите [Starship](https://starship.rs/) и проверьте доступность `starship.exe` через `PATH`. Скопируйте [starship.toml](terminal/starship.toml) в `%USERPROFILE%\.config\starship.toml` или по пути из `STARSHIP_CONFIG`. Замените прежнюю инициализацию в `$PROFILE` [готовым блоком PowerShell](README.md#starship-prompt). Он пропускает повышенные сеансы. Для Windows PowerShell 5.1 повторите в его профиле. Откройте новую вкладку.

Для вывода информации о системе установите [Winfetch](https://github.com/lptstr/winfetch), скопируйте [winfetch.ps1](terminal/winfetch.ps1) в `%USERPROFILE%\.config\winfetch\config.ps1` и выполните `winfetch`.

### Сочетания клавиш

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
