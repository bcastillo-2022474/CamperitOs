-- CamperitOs: configuración mínima de Hyprland (Lua, Hyprland >= 0.55). Se irá ampliando.
-- Referencia: https://wiki.hypr.land/configuring/

-- CAMPERITOS_MOD permite cambiar la tecla principal sin tocar el archivo (lo usa `just dev`).
local mod      = os.getenv("CAMPERITOS_MOD") or "SUPER"

-- Dónde viven las configs de waybar, kitty, etc. `just dev` apunta CAMPERITOS_CONFIG al repo para ver
-- los cambios al instante; en un sistema instalado son los enlaces de ~/.config.
local cfg = os.getenv("CAMPERITOS_CONFIG") or ((os.getenv("HOME") or "") .. "/.config")
local function q(path) return "'" .. path .. "'" end

local terminal = "kitty --config " .. q(cfg .. "/kitty/kitty.conf")
local menu     = "fuzzel --config " .. q(cfg .. "/fuzzel/fuzzel.ini")

-- Paleta CamperitOs (la misma del sitio): ink 17130f, cream f3ecdd, achiote ee5a24.
local achiote, ink, muted = "rgba(ee5a24ff)", "rgba(17130fff)", "rgba(5a5044aa)"

-- CAMPERITOS_SCALE lo usa `just dev --scale`: la ventana anidada hereda la escala de tu pantalla ("auto").
hl.monitor({ output = "", mode = "preferred", position = "auto", scale = os.getenv("CAMPERITOS_SCALE") or "auto" })

hl.on("hyprland.start", function()
    hl.exec_cmd("swaybg -c 17130f")
    hl.exec_cmd("waybar -c " .. q(cfg .. "/waybar/config.jsonc") .. " -s " .. q(cfg .. "/waybar/style.css"))
    hl.exec_cmd("mako --config " .. q(cfg .. "/mako/config"))
    hl.exec_cmd("hypridle")
end)

hl.config({
    input = {
        kb_layout    = "latam",
        follow_mouse = 1,
        touchpad     = { natural_scroll = true },
    },
    general = {
        gaps_in     = 5,
        gaps_out    = 10,
        border_size = 2,
        col = {
            active_border   = achiote,
            inactive_border = muted,
        },
        layout = "dwindle",
    },
    decoration = {
        rounding = 10,
        active_opacity   = 1.0,
        inactive_opacity = 0.96,
        shadow = { enabled = true, range = 12, render_power = 3, color = 0xee000000 },
        blur   = { enabled = true, size = 4, passes = 2, vibrancy = 0.17 },
    },
    animations = { enabled = true },
    misc = {
        force_default_wallpaper = 0,    -- sin fondos de la mascota de Hyprland
        disable_hyprland_logo   = true,
    },
})

hl.bind(mod .. " + Return", hl.dsp.exec_cmd(terminal))
hl.bind(mod .. " + Space",  hl.dsp.exec_cmd(menu))
hl.bind(mod .. " + Q",      hl.dsp.window.close())
hl.bind(mod .. " + L",      hl.dsp.exec_cmd("hyprlock"))
hl.bind(mod .. " + SHIFT + E", hl.dsp.exit())

hl.bind(mod .. " + left",  hl.dsp.focus({ direction = "left" }))
hl.bind(mod .. " + right", hl.dsp.focus({ direction = "right" }))
hl.bind(mod .. " + up",    hl.dsp.focus({ direction = "up" }))
hl.bind(mod .. " + down",  hl.dsp.focus({ direction = "down" }))

for i = 1, 4 do
    hl.bind(mod .. " + " .. i,           hl.dsp.focus({ workspace = i }))
    hl.bind(mod .. " + SHIFT + " .. i,   hl.dsp.window.move({ workspace = i }))
end
