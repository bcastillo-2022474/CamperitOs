-- CamperitOs: configuración mínima de Hyprland (Lua, Hyprland >= 0.55). Se irá ampliando.
-- Referencia: https://wiki.hypr.land/configuring/

-- CAMPERITOS_MOD permite cambiar la tecla principal sin tocar el archivo (lo usa `just dev`).
local mod      = os.getenv("CAMPERITOS_MOD") or "SUPER"
local terminal = "kitty"
local menu     = "fuzzel"

hl.monitor({ output = "", mode = "preferred", position = "auto", scale = "auto" })

hl.on("hyprland.start", function()
    hl.exec_cmd("waybar")
    hl.exec_cmd("mako")
    hl.exec_cmd("hypridle")
end)

hl.config({
    input = {
        kb_layout    = "latam",
        follow_mouse = 1,
        touchpad     = { natural_scroll = true },
    },
    general = {
        gaps_in     = 4,
        gaps_out    = 8,
        border_size = 2,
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
