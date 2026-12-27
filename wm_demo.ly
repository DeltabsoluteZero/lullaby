struct Window { id, x, y, w, h }

fn log_box(label: str, win: Window) {
    print label;
    print win.x;
    print win.y;
    print win.w;
    print win.h;
    return 0;
}

let master = Window { id: 1, x: 0, y: 0, w: 800, h: 720 };
let stack  = Window { id: 2, x: 800, y: 0, w: 480, h: 720 };

master.w = 760;
stack.x = 760;
stack.w = 520;

log_box("Master Window:", master);
log_box("Stack Window:", stack);
