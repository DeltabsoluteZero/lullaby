#include <X11/Xlib.h>
#include <X11/keysym.h>
#include <stdint.h>
#include <stdlib.h>

static Display* ly_dpy = NULL;
static Window ly_root = 0;
static XEvent ly_ev;
static Window ly_clients[256];
static int64_t ly_client_count = 0;
static int64_t ly_focused = 0;

int64_t wm_init(void) {
    ly_dpy = XOpenDisplay(NULL);
    if (!ly_dpy) return 0;
    ly_root = DefaultRootWindow(ly_dpy);
    XSelectInput(ly_dpy, ly_root, SubstructureRedirectMask | SubstructureNotifyMask | KeyPressMask);

    KeySym keys[] = { XK_Return, XK_q, XK_j, XK_k, XK_h, XK_l, XK_space };
    for (int i = 0; i < 7; i++) {
        KeyCode kc = XKeysymToKeycode(ly_dpy, keys[i]);
        XGrabKey(ly_dpy, kc, Mod1Mask, ly_root, True, GrabModeAsync, GrabModeAsync);
    }

    XSync(ly_dpy, False);
    return 1;
}

int64_t wm_screen_w(void) { return DisplayWidth(ly_dpy, DefaultScreen(ly_dpy)); }
int64_t wm_screen_h(void) { return DisplayHeight(ly_dpy, DefaultScreen(ly_dpy)); }
int64_t wm_count(void)    { return ly_client_count; }
int64_t wm_focused(void)  { return ly_focused; }
int64_t wm_get_client(int64_t i) { return (i >= 0 && i < ly_client_count) ? (int64_t)ly_clients[i] : 0; }

void wm_focus_next(void) {
    if (ly_client_count > 0) ly_focused = (ly_focused + 1) % ly_client_count;
}

void wm_focus_prev(void) {
    if (ly_client_count > 0) ly_focused = (ly_focused - 1 + ly_client_count) % ly_client_count;
}

void wm_swap_master(void) {
    if (ly_client_count > 1 && ly_focused > 0 && ly_focused < ly_client_count) {
        Window tmp = ly_clients[0];
        ly_clients[0] = ly_clients[ly_focused];
        ly_clients[ly_focused] = tmp;
        ly_focused = 0;
    }
}

// 1=Map, 2=Destroy, 3=Alt+Enter, 4=Alt+Q, 5=Alt+J, 6=Alt+K, 7=Alt+H, 8=Alt+L, 9=Alt+Space
int64_t wm_next_event(void) {
    XNextEvent(ly_dpy, &ly_ev);
    if (ly_ev.type == MapRequest) {
        Window w = ly_ev.xmaprequest.window;
        if (ly_client_count < 256) {
            ly_clients[ly_client_count] = w;
            ly_focused = ly_client_count;
            ly_client_count++;
        }
        return 1;
    }
    if (ly_ev.type == DestroyNotify) {
        Window w = ly_ev.xdestroywindow.window;
        for (int64_t i = 0; i < ly_client_count; i++) {
            if (ly_clients[i] == w) {
                for (int64_t j = i; j < ly_client_count - 1; j++) {
                    ly_clients[j] = ly_clients[j + 1];
                }
                ly_client_count--;
                if (ly_focused >= ly_client_count && ly_focused > 0) {
                    ly_focused = ly_client_count - 1;
                }
                break;
            }
        }
        return 2;
    }
    if (ly_ev.type == KeyPress) {
        KeySym sym = XLookupKeysym(&ly_ev.xkey, 0);
        if (sym == XK_Return) return 3;
        if (sym == XK_q)      return 4;
        if (sym == XK_j)      return 5;
        if (sym == XK_k)      return 6;
        if (sym == XK_h)      return 7;
        if (sym == XK_l)      return 8;
        if (sym == XK_space)  return 9;
    }
    return 0;
}

void wm_place(int64_t win, int64_t x, int64_t y, int64_t w, int64_t h, int64_t focused) {
    if (w < 10) w = 10;
    if (h < 10) h = 10;
    XSetWindowBorderWidth(ly_dpy, (Window)win, 3);
    XSetWindowBorder(ly_dpy, (Window)win, focused ? 0x89B4FA : 0x313244);
    XMapWindow(ly_dpy, (Window)win);
    XMoveResizeWindow(ly_dpy, (Window)win, (int)x, (int)y, (unsigned int)w, (unsigned int)h);
    if (focused) {
        XSetInputFocus(ly_dpy, (Window)win, RevertToPointerRoot, CurrentTime);
        XRaiseWindow(ly_dpy, (Window)win);
    }
    XFlush(ly_dpy);
}

void wm_spawn_term(void) {
    system("aterm &");
}

void wm_kill_focused(void) {
    if (ly_client_count > 0 && ly_focused >= 0 && ly_focused < ly_client_count) {
        XKillClient(ly_dpy, ly_clients[ly_focused]);
        XFlush(ly_dpy);
    }
}
