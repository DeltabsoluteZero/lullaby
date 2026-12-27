import_c "x11_bridge.h";
extern fn wm_init();
extern fn wm_screen_w();
extern fn wm_screen_h();
extern fn wm_count();
extern fn wm_focused();
extern fn wm_get_client(i);
extern fn wm_focus_next();
extern fn wm_focus_prev();
extern fn wm_swap_master();
extern fn wm_next_event();
extern fn wm_place(win, x, y, w, h, focused);
extern fn wm_spawn_term();
extern fn wm_kill_focused();

fn relayout(sw, sh, ratio) {
    let n = wm_count();
    if (n == 0) {
        return 0;
    }

    let gap = 8;
    let foc = wm_focused();

    if (n == 1) {
        wm_place(wm_get_client(0), gap, gap, sw - (gap * 2), sh - (gap * 2), 1);
        return 0;
    }

    let master_w = ((sw - (gap * 3)) * ratio) / 100;
    let stack_w  = (sw - (gap * 3)) - master_w;
    let stack_x  = master_w + (gap * 2);

    let master_foc = 0;
    if (foc == 0) {
        master_foc = 1;
    }
    wm_place(wm_get_client(0), gap, gap, master_w, sh - (gap * 2), master_foc);

    let stack_n = n - 1;
    let each_h = (sh - (gap * (stack_n + 1))) / stack_n;

    for (let i = 0; i < stack_n; i = i + 1) {
        let idx = i + 1;
        let y = gap + (i * (each_h + gap));
        let is_foc = 0;
        if (idx == foc) {
            is_foc = 1;
        }
        wm_place(wm_get_client(idx), stack_x, y, stack_w, each_h, is_foc);
    }
    return 0;
}

print "Starting LullabyWM v2...";
if (wm_init() == 0) {
    print "Failed to open DISPLAY=:0";
    return 1;
}

let sw = wm_screen_w();
let sh = wm_screen_h();
let ratio = 60;

while (1 == 1) {
    let ev = wm_next_event();
    if (ev == 1) {
        relayout(sw, sh, ratio);
    } else if (ev == 2) {
        relayout(sw, sh, ratio);
    } else if (ev == 3) {
        wm_spawn_term();
    } else if (ev == 4) {
        wm_kill_focused();
    } else if (ev == 5) {
        wm_focus_next();
        relayout(sw, sh, ratio);
    } else if (ev == 6) {
        wm_focus_prev();
        relayout(sw, sh, ratio);
    } else if (ev == 7) {
        if (ratio > 25) {
            ratio = ratio - 5;
            relayout(sw, sh, ratio);
        }
    } else if (ev == 8) {
        if (ratio < 80) {
            ratio = ratio + 5;
            relayout(sw, sh, ratio);
        }
    } else if (ev == 9) {
        wm_swap_master();
        relayout(sw, sh, ratio);
    }
}
