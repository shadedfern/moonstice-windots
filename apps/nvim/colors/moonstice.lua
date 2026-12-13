-- Lunar Graphite for Neovim
vim.o.background = "dark"
vim.cmd("highlight clear")
vim.g.colors_name = "moonstice"

local function paint(groups, fg, bg, options)
  local style = options or {}
  style.fg, style.bg = fg, bg
  for group in groups:gmatch("%S+") do
    vim.api.nvim_set_hl(0, group, style)
  end
end

paint("Normal NormalNC", "#D5D8E2", "#1A1C22")
paint("NormalFloat Pmenu StatusLineNC TabLine", "#D5D8E2", "#252831")
paint("FloatBorder", "#959DB8", "#252831")
paint("WinSeparator NonText Whitespace", "#737986")
paint("SignColumn FoldColumn LineNr", "#A0A5B3", "#1A1C22")
paint("CursorLine ColorColumn CursorColumn", nil, "#252831")
paint("CursorLineNr", "#EAECF2", "#252831", { bold = true })
paint("StatusLine TabLineSel PmenuSel", "#111216", "#B9C1D8")
paint("Visual Folded", "#EAECF2", "#393D48")
paint("Search", "#111216", "#D6C3A0")
paint("IncSearch CurSearch", "#111216", "#AAC5CB")
paint("MatchParen", "#EAECF2", "#4B526A", { bold = true })
paint("Comment", "#A0A5B3", nil, { italic = true })
paint("Identifier Operator Delimiter", "#D5D8E2")
paint("Function Title Directory DiagnosticHint", "#B9C1D8")
paint("Statement Keyword PreProc Special", "#C2B5D2")
paint("Type DiagnosticInfo", "#AAC5CB")
paint("String Character Added", "#A9C2AF")
paint("Constant Number Boolean DiagnosticWarn WarningMsg Changed", "#D6C3A0")
paint("Error ErrorMsg DiagnosticError Removed", "#DD969A")
paint("DiffAdd", "#A9C2AF", "#23332B")
paint("DiffDelete", "#DD969A", "#37272D")
paint("DiffChange", "#B9C1D8", "#30343D")
paint("DiffText", "#EAECF2", "#4B526A")

local ansi = {
  "#30343D", "#C47B80", "#8FAF9A", "#C0AB85", "#959DB8", "#A79CB9", "#8FADB4", "#D5D8E2",
  "#737986", "#DD969A", "#A9C2AF", "#D6C3A0", "#B9C1D8", "#C2B5D2", "#AAC5CB", "#EAECF2",
}
for index, color in ipairs(ansi) do
  vim.g["terminal_color_" .. (index - 1)] = color
end
