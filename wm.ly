import_c "x11_bridge.h";
extern fn wm_init();
extern fn wm_screen_w();
extern fn wm_screen_h();
extern fn wm_bar_height();
extern fn wm_cur_ws();
extern fn wm_focused();
extern fn wm_ws_count(ws);
extern fn wm_ws_client_idx(k);
extern fn wm_get_client(idx);
extern fn wm_switch_ws(ws);
extern fn wm_move_to_ws(ws);
extern fn wm_focus_next();
extern fn wm_swap_master();
extern fn wm_next_event();
extern fn wm_place(win, x, y, w, h, focused);
extern fn wm_draw_bar(status: str);
extern fn wm_parse_cfg_int(text: str, key: str, fallback);
extern fn wm_spawn_term();
extern fn wm_kill_focused();

fn update_bar(ratio) {
    let ws = wm_cur_ws();
    let count = wm_ws_count(ws);
    let status = "LullabyWM v3  |  Windows: " + int_to_str(count) + "  |  Split: " + int_to_str(ratio) + "%";
    wm_draw_bar(status);
    return 0;
}

fn relayout(sw, sh, bar_h, gap, ratio) {
    let ws = wm_cur_ws();
    let n = wm_ws_count(ws);
    update_bar(ratio);

    if (n == 0) {
        return 0;
    }

    let foc = wm_focused();
    let usable_y = bar_h + gap;
    let usable_h = sh - bar_h - (gap * 2);

    if (n == 1) {
        let idx0 = wm_ws_client_idx(0);
        wm_place(wm_get_client(idx0), gap, usable_y, sw - (gap * 2), usable_h, 1);
        return 0;
    }

    let master_w = ((sw - (gap * 3)) * ratio) / 100;
    let stack_w  = (sw - (gap * 3)) - master_w;
    let stack_x  = master_w + (gap * 2);

    let m_idx = wm_ws_client_idx(0);
    let m_foc = 0;
    if (m_idx == foc) {
        m_foc = 1;
    }
    wm_place(wm_get_client(m_idx), gap, usable_y, master_w, usable_h, m_foc);

    let stack_n = n - 1;
    let each_h = (usable_h - (gap * (stack_n - 1))) / stack_n;

    for (let i = 0; i < stack_n; i = i + 1) {
        let c_idx = wm_ws_client_idx(i + 1);
        let y = usable_y + (i * (each_h + gap));
        let is_foc = 0;
        if (c_idx == foc) {
            is_foc = 1;
        }
        wm_place(wm_get_client(c_idx), stack_x, y, stack_w, each_h, is_foc);
    }
    return 0;
}

// Load config file using Lullaby's native read_file()!
let cfg = read_file("lullabywm.conf");
let gap   = wm_parse_cfg_int(cfg, "gap", 8);
let ratio = wm_parse_cfg_int(cfg, "ratio", 60);

print "Starting LullabyWM v3 (Workspaces + LullabyBar + Config)...";
if (wm_init() == 0) {
    print "Failed to open DISPLAY=:0";
    return 1;
}

let sw = wm_screen_w();
let sh = wm_screen_h();
let bar_h = wm_bar_height();
update_bar(ratio);

while (1 == 1) {
    let ev = wm_next_event();
    if (ev == 1) {
        relayout(sw, sh, bar_h, gap, ratio);
    } else if (ev == 2) {
        relayout(sw, sh, bar_h, gap, ratio);
    } else if (ev == 3) {
        wm_spawn_term();
    } else if (ev == 4) {
        wm_kill_focused();
    } else if (ev == 5) {
        wm_focus_next();
        relayout(sw, sh, bar_h, gap, ratio);
    } else if (ev == 7) {
        if (ratio > 25) {
            ratio = ratio - 5;
            relayout(sw, sh, bar_h, gap, ratio);
        }
    } else if (ev == 8) {
        if (ratio < 80) {
            ratio = ratio + 5;
            relayout(sw, sh, bar_h, gap, ratio);
        }
    } else if (ev == 9) {
        wm_swap_master();
        relayout(sw, sh, bar_h, gap, ratio);
    } else if (ev >= 10) {
        if (ev <= 13) {
            wm_switch_ws(ev - 10);
            relayout(sw, sh, bar_h, gap, ratio);
        } else if (ev >= 20) {
            wm_move_to_ws(ev - 20);
            relayout(sw, sh, bar_h, gap, ratio);
        }
    }
}
