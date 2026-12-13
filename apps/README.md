# Lunar Graphite for Windows 11

[Moonstice desktop](../DESKTOP.md) · [Русский](README.ru.md) · [Setup](../installer/README.md) · [Sources and licenses](../CREDITS.md#application-themes)

If you used Setup, skip any file copies it already completed. Look for staged packages and snippets under `%USERPROFILE%\Moonstice\Imports`.

Install any theme independently. Download the repository ZIP and extract it first, or save individual files with **Download raw file**. Keep the XPI, VSIX and Telegram packages intact. Back up files with matching names and note your current theme. These presets need no Windhawk rules, administrator privileges or account exports.

| Communication | Work | Development |
| --- | --- | --- |
| [Vesktop](#vesktop) | [Obsidian](#obsidian) | [Zed](#zed) |
| [Telegram Desktop](#telegram-desktop) | [Zen](#zen) | [VS Code](#vs-code) |
| [Thunderbird](#thunderbird) | | [Neovim](#neovim) |

## Vesktop

1. Select a dark appearance. Open **User Settings → Vencord → Themes** and click **Open Themes Folder**.
2. Copy [Moonstice.theme.css](vesktop/Moonstice.theme.css) there. Refresh the theme list and enable **Lunar Graphite**. Disable competing themes if colors overlap.
3. Check the channel list, composer, mentions, code blocks and menus. The translucent controls sit over a graphite background inside the app. Desktop blur is optional and depends on the window renderer.

To revert, disable Lunar Graphite and remove the CSS file. Your plugins and server settings stay in place.

## Telegram Desktop

Save your current theme and wallpaper. Under **Settings → Chat Settings**, open the wallpaper file picker, select [Moonstice.tdesktop-theme](telegram/Moonstice.tdesktop-theme) and confirm the preview. Check incoming and outgoing bubbles, timestamps and unread badges. To revert, select the previous theme and wallpaper.

## Thunderbird

Open **Add-ons and Themes**. In the gear menu, choose **Install Add-on From File…** and select [Moonstice.xpi](thunderbird/Moonstice.xpi). Enable **Lunar Graphite** under **Themes**. Check tabs, folder selection and search. To revert, enable the previous theme and remove Lunar Graphite from its menu.

## Obsidian

Use the default theme in dark mode. Under **Settings → Appearance → CSS snippets**, open the snippets folder of the intended vault. Copy [Moonstice.css](obsidian/Moonstice.css), reload the list and enable **Moonstice**. Check headings, links and code in both editing and reading views. Disable the snippet to revert.

## Zen

1. Choose dark mode. In `about:support`, open the current **Profile Folder**. Close Zen before editing files. Create the `chrome` subfolder if missing.
2. Copy [Moonstice.css](zen/Moonstice.css) into `chrome`. Add the following line at the top of `chrome\userChrome.css` before other rules, after any `@charset` declaration. Create the file if missing.

   ```css
   @import url("Moonstice.css");
   ```

3. In `about:config`, record the previous value of `toolkit.legacyUserProfileCustomizations.stylesheets`, set it to `true` and restart Zen. Check the active tab and address bar. Private windows and site content keep their existing styling.

To revert, remove the import and the copied file, restore the preference if you changed it and restart. Keep the preference enabled if other custom styles require it.

## Zed

Copy [moonstice.json](zed/moonstice.json) to `%APPDATA%\Zed\themes\`, creating the folder if needed. Restart Zed, press `Ctrl+K Ctrl+T` and select **Lunar Graphite**. Check the gutter, syntax and terminal. Select your old theme before removing the file.

## VS Code

Run **Extensions: Install from VSIX…** in the Command Palette, select [Moonstice.vsix](Moonstice.vsix), then choose **Lunar Graphite** with `Ctrl+K Ctrl+T`. Check the editor, diff view and integrated terminal. To revert, switch themes and uninstall `shadedfern.moonstice`.

## Neovim

Run `:echo stdpath('config')` to locate the configuration directory (normally `%LOCALAPPDATA%\nvim`). Copy [moonstice.lua](nvim/colors/moonstice.lua) into its `colors` subfolder. Preview with `:colorscheme moonstice`. To persist it, add `vim.cmd("colorscheme moonstice")` after your theme setup in `init.lua`. Remove that line and the copied file to revert, then restart Neovim.

## Verification

These themes target Windows 11. Visual checks on Windows are pending. Discord and Zen updates can change CSS selectors. If a control looks wrong, disable the theme first and include the app version and display scale in your report.

From the repository root, run `py -3 apps/check.py` with Python 3.10+ to compare the editor palettes with Windows Terminal and verify the three packages. Add `--build` to rebuild Telegram and Thunderbird. To rebuild the VSIX with Node.js and [vsce](https://code.visualstudio.com/api/working-with-extensions/publishing-extension), run the following in PowerShell.

```powershell
Push-Location .\apps\vscode
try { npx @vscode/vsce@4.1.1 package --no-dependencies --out ..\Moonstice.vsix }
finally { Pop-Location }
py -3 apps/check.py
```
