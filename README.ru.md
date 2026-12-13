# Moonstice для Windows 11

[EN](README.md) · [Рабочий стол](DESKTOP.ru.md) · [Приложения](apps/README.ru.md) · [Установщик](installer/README.ru.md) · [Снимки](#снимки-экрана)

Панель YASB, плавающая панель задач и терминал с акриловым фоном для Windows 11. Восемь приложений используют ту же палитру Lunar Graphite.

**Запуск одной командой** · PowerShell 5.1 или 7. После публикации первого релиза запустите в терминале от обычного пользователя.

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/shadedfern/moonstice-windots/main/installer/Get-Moonstice.ps1)))
```

Выберите `apps` или `desktop`. [Загрузчик](installer/Get-Moonstice.ps1) скачает ZIP во временный каталог, проверит SHA-256 и запустит мастер. Установка начнётся после подтверждения плана. Для ручной проверки используйте [инструкцию](ops/security-and-releases.ru.md).

**Из архива или клона**

Распакуйте **moonstice-apps.zip** со страницы [релизов](https://github.com/shadedfern/moonstice-windots/releases) и откройте PowerShell в распакованной папке. В клоне с Go 1.25+ замените `.\Setup.cmd` на `.\Setup.ps1` во всех примерах. Проверьте, куда попадут темы Zed и Vesktop.

```powershell
.\Setup.cmd install zed vesktop --dry-run
```

## Идея

Я собрал Moonstice для своего ноутбука. На снимках Windows 11 26H2, YASB 2.0.9, Windhawk 1.7.3, Terminal 1.24 и Starship 1.27. Масштаб, сборка Windows и версии модов влияют на результат. Темы приложений ещё предстоит проверить в Windows.

## Устройство

| Набор | Содержимое |
| --- | --- |
| [moonstice-desktop.zip](DESKTOP.ru.md) | Выберите `yasb`, `terminal`, `starship` или `hotkeys`. Настройте Windhawk вручную. |
| [moonstice-apps.zip](apps/README.ru.md) | Vesktop, Telegram, Thunderbird, Zen, Obsidian, Zed, VS Code и Neovim |

## Рабочий цикл

1. Запустите `.\Setup.cmd list` из выбранного набора. Закройте приложение, настройки которого меняете.
2. Повторите команду из первого примера без `--dry-run` и подтвердите список файлов. Для интерактивного выбора запустите `.\Setup.cmd` без аргументов.
3. Включите тему в приложении по [инструкции](apps/README.ru.md). Команда `status` проверяет файлы. Выбор активной темы хранит само приложение.

## Установка и обновление

Для рабочего стола сначала проверьте [зависимости](DESKTOP.ru.md). После распаковки **moonstice-desktop.zip** выполните предпросмотр.

```powershell
.\Setup.cmd install yasb --dry-run
```

Уберите `--dry-run` для установки. Перезагрузите YASB и проверьте часы, батарею и центр управления. Для Terminal потребуется объединить настройки.

Для обновления распакуйте свежий набор в отдельный каталог. В каталоге приложений выполните `.\Setup.cmd update zed --dry-run`. Вместо `zed` можно указать другой компонент из этого набора. Для удаления замените `update` на `uninstall`. [Команды, пути и восстановление](installer/README.ru.md) описаны отдельно.

## Безопасность

Проверьте [контрольную сумму архива](ops/security-and-releases.ru.md) до запуска. Используйте обычную учётную запись и сохраните свои настройки. Setup не меняет реестр и не запускает whkd. Привязки заменяют системные сочетания только во время работы whkd.

## Разработка

Принимаю исправления, адаптации и предложения через issues и pull requests. Укажите версии программ и результаты проверки. Скройте личные данные на скриншотах.

[Правила участия](CONTRIBUTING.md) · [Проверки и сборка](ops/README.ru.md) · [Источники](CREDITS.md) · [Лицензия](LICENSE)

## Снимки экрана

![Рабочий стол с панелью YASB и доком FrostyGlass](screenshots/desktop.png)

<details>
<summary>Центр управления, календарь, терминал и поиск</summary>

![Быстрые действия и настройки питания](screenshots/control-center.png)

![Календарь YASB](screenshots/calendar.png)

![Терминал с палитрой Lunar Graphite](screenshots/terminal.png)

![Поиск Windows с оформлением Windhawk](screenshots/windows-search.png)

</details>

[Solstice](https://github.com/shadedfern/solstice-dots) · [Think](https://github.com/shadedfern/limine-think)
