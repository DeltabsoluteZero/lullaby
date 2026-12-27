#include <X11/Xlib.h>
#include <stdint.h>

static Display* ly_dpy = NULL;
static Window ly_root = 0;
static XEvent ly_ev;

int64_t wm_init(void) {
    ly_dpy = XOpenDisplay(NULL);
    if (!ly_dpy) return 0;
    ly_root = DefaultRootWindow(ly_dpy);
    XSelectInput(ly_dpy, ly_root, SubstructureRedirectMask | SubstructureNotifyMask);
    XSync(ly_dpy, False);
    return 1;
}

int64_t wm_screen_w(void) { return DisplayWidth(ly_dpy, DefaultScreen(ly_dpy)); }
int64_t wm_screen_h(void) { return DisplayHeight(ly_dpy, DefaultScreen(ly_dpy)); }

// Returns 1 on MapRequest, 2 on DestroyNotify, 0 otherwise
int64_t wm_next_event(void) {
    XNextEvent(ly_dpy, &ly_ev);
    if (ly_ev.type == MapRequest) return 1;
    if (ly_ev.type == DestroyNotify) return 2;
    return 0;
}

int64_t wm_event_win(void) {
    if (ly_ev.type == MapRequest) return (int64_t)ly_ev.xmaprequest.window;
    if (ly_ev.type == DestroyNotify) return (int64_t)ly_ev.xdestroywindow.window;
    return 0;
}

void wm_map_and_place(int64_t win, int64_t x, int64_t y, int64_t w, int64_t h) {
    XMapWindow(ly_dpy, (Window)win);
    XMoveResizeWindow(ly_dpy, (Window)win, (int)x, (int)y, (unsigned int)w, (unsigned int)h);
    XSetInputFocus(ly_dpy, (Window)win, RevertToPointerRoot, CurrentTime);
    XFlush(ly_dpy);
}
