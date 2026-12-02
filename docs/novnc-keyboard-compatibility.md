# Configura noVNC Keyboard Compatibility Report & Test Procedure

## 1. Root Cause Analysis (Why Previous Shortcuts Failed in noVNC)

| Key Class | Local Terminal | Browser / Proxmox noVNC | Status in Configura |
|---|---|---|---|
| `Alt+<key>` (`Alt-i`, `Alt-t`, `Alt-1..3`) | Works as ESC-prefixed sequence | Often intercepted by Chromium/Firefox menus or host WM (`ModAlt` dropped) | Secondary only (`noVNC-safe: false`) |
| `F5`, `F6`, `F11`, `F12` | Works as CSI sequences | Intercepted by browser (Reload, Address Bar, Fullscreen, DevTools) | Secondary only (`noVNC-safe: false`) |
| `Ctrl+\`, `Ctrl+]`, `Ctrl+6`, `Ctrl+/` | Works in most local terminals | Punctuation/shifted X11 keysyms vary across noVNC/QEMU; `Ctrl+\` risks `SIGQUIT` | Secondary only (`noVNC-safe: false`) |
| **`Ctrl+A..Z` (`Ctrl-k`, `Ctrl-e`, `Ctrl-s`, etc.)** | Standard ASCII `0x01..0x1A` | Reliably forwarded by browser → noVNC → QEMU → Linux tty → `tcell` | **Primary (`noVNC-safe: true`)** |
| **`Tab`, `Enter`, `Esc`, Arrows, `a-z`, `0-9`** | Standard | Reliably forwarded | **Primary (`noVNC-safe: true`)** |

## 2. Primary noVNC Navigation System (`Ctrl-k` Prefix + Command Palette)

Controlled centrally by `NavController` (`internal/action/nav_controller.go`) and `configura.novnccompatibility` (`auto` | `enabled` | `disabled`).

| Sequence | Action |
|---|---|
| `Ctrl-k` then `e` / `E` | Focus Explorer / Toggle Explorer |
| `Ctrl-k` then `i` / `I` | Focus Intelligence / Toggle Intelligence |
| `Ctrl-k` then `c` / `d` / `r` | Intelligence `COMP` / `DOCS` / `PROF` tab |
| `Ctrl-k` then `b` / `B` | Toggle Bottom Panel / Focus Bottom Panel |
| `Ctrl-k` then `o` | Open System Documentation Explorer |
| `Ctrl-k` then `p` (or `:palette`) | Open searchable Command Palette |
| `Ctrl-k` then `?` (or `:keys`) | Open Dynamic Shortcut Reference |
| `Ctrl-k` then `1` / `2` / `3` / `4` | Focus Editor / Explorer / Intelligence / Bottom Panel |
| `Ctrl-k` then `n` / `N` / `w` / `R` | Next / Prev / Close / Reopen Editor Tab |
| `Ctrl-k` then `s` / `Space` / `k` | Next Split / Autocomplete / Cut Line |

## 3. Manual noVNC Verification Procedure (Proxmox / Browser Console)

1. Open Configura inside a Proxmox noVNC terminal (`configura /etc/nftables.conf`).
2. Verify the top bar shows `[Ctrl-k p:Palette Ctrl-k e:Tree Ctrl-k i:Intel Ctrl-k ?:Keys]`.
3. Press `Ctrl-k` — confirm the top bar switches to `NAV (Ctrl-k): ...` and no character is inserted into the editor.
4. Press `e` — confirm Explorer gains focus; navigate with `j`/`k` or `Up`/`Down`, press `Esc` to return to Editor.
5. Press `Ctrl-k` then `i` — confirm Intelligence gains focus; press `1`, `2`, `3` (or `Left`/`Right`) to switch `COMP`, `DOCS`, `PROF`.
6. Press `Ctrl-k` then `p` — confirm Command Palette opens; type `bottom`, press `Enter` to toggle Bottom Panel.
7. Press `Ctrl-k` then `?` — confirm Dynamic Shortcut Reference opens and lists live bindings and `noVNC` flags.
8. Press `Ctrl-k` and wait > 1.5s — confirm prefix cancels cleanly without inserting characters.
