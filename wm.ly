import_c "x11_bridge.h";
extern fn wm_init();
extern fn wm_screen_w();
extern fn wm_screen_h();
extern fn wm_next_event();
extern fn wm_event_win();
extern fn wm_map_and_place(win, x, y, w, h);

struct Box { x, y, w, h }

fn tile_window(count, sw, sh) -> Box {
    // Master window takes left 60%; subsequent windows tile on the right 40%
    let master_w = (sw * 60) / 100;
    if (count == 0) {
        return Box { x: 0, y: 0, w: master_w, h: sh };
    }
    return Box { x: master_w, y: 0, w: sw - master_w, h: sh };
}

print "Starting " + "LullabyWM...";

if (wm_init() == 0) {
    print "Could not open X display (start Xvfb or Termux:X11 first)";
    return 1;
}

let sw = wm_screen_w();
let sh = wm_screen_h();
let win_count = 0;

while (1 == 1) {
    let ev = wm_next_event();
    if (ev == 1) {
        let w = wm_event_win();
        let master_w = (sw * 60) / 100;
        if (win_count == 0) {
            wm_map_and_place(w, 0, 0, master_w, sh);
        } else {
            wm_map_and_place(w, master_w, 0, sw - master_w, sh);
        }
        win_count = win_count + 1;
        print "Tiled new window!";
    }
}
