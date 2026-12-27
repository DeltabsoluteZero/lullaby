#include <X11/Xlib.h>
#include <X11/keysym.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static Display* ly_dpy = NULL;
static Window ly_root = 0;
static Window ly_bar = 0;
static GC ly_gc = 0;
static XEvent ly_ev;

static Window ly_clients[256];
static int64_t ly_ws[256];
static int64_t ly_client_count = 0;
static int64_t ly_cur_ws = 0;
static int64_t ly_focused = -1;
static int64_t ly_bar_h = 28;

int64_t wm_bar_height(void) { return ly_bar_h; }
int64_t wm_cur_ws(void)     { return ly_cur_ws; }
int64_t wm_focused(void)    { return ly_focused; }

int64_t wm_init(void) {
    ly_dpy = XOpenDisplay(NULL);
    if (!ly_dpy) return 0;
    ly_root = DefaultRootWindow(ly_dpy);
    XSelectInput(ly_dpy, ly_root, SubstructureRedirectMask | SubstructureNotifyMask | KeyPressMask);

    int sw = DisplayWidth(ly_dpy, DefaultScreen(ly_dpy));
    ly_bar = XCreateSimpleWindow(ly_dpy, ly_root, 0, 0, sw, ly_bar_h, 0, 0x1E1E2E, 0x1E1E2E);
    XSetWindowAttributes wa;
    wa.override_redirect = True;
    XChangeWindowAttributes(ly_dpy, ly_bar, CWOverrideRedirect, &wa);
    XMapWindow(ly_dpy, ly_bar);
    ly_gc = XCreateGC(ly_dpy, ly_bar, 0, NULL);

    KeySym keys[] = { XK_Return, XK_q, XK_j, XK_k, XK_h, XK_l, XK_space, XK_1, XK_2, XK_3, XK_4 };
    for (int i = 0; i < 11; i++) {
        KeyCode kc = XKeysymToKeycode(ly_dpy, keys[i]);
        XGrabKey(ly_dpy, kc, Mod1Mask, ly_root, True, GrabModeAsync, GrabModeAsync);
        if (i >= 7) {
            XGrabKey(ly_dpy, kc, Mod1Mask | ShiftMask, ly_root, True, GrabModeAsync, GrabModeAsync);
        }
    }

    XSync(ly_dpy, False);
    return 1;
}

int64_t wm_screen_w(void) { return DisplayWidth(ly_dpy, DefaultScreen(ly_dpy)); }
int64_t wm_screen_h(void) { return DisplayHeight(ly_dpy, DefaultScreen(ly_dpy)); }

int64_t wm_ws_count(int64_t ws) {
    int64_t c = 0;
    for (int64_t i = 0; i < ly_client_count; i++) {
        if (ly_ws[i] == ws) c++;
    }
    return c;
}

// Returns the k-th visible window index in the current workspace
int64_t wm_ws_client_idx(int64_t k) {
    int64_t seen = 0;
    for (int64_t i = 0; i < ly_client_count; i++) {
        if (ly_ws[i] == ly_cur_ws) {
            if (seen == k) return i;
            seen++;
        }
    }
    return -1;
}

int64_t wm_get_client(int64_t idx) {
    return (idx >= 0 && idx < ly_client_count) ? (int64_t)ly_clients[idx] : 0;
}

void wm_sync_visibility(void) {
    int64_t first_visible = -1;
    int64_t focused_visible = 0;
    for (int64_t i = 0; i < ly_client_count; i++) {
        if (ly_ws[i] == ly_cur_ws) {
            XMapWindow(ly_dpy, ly_clients[i]);
            if (first_visible == -1) first_visible = i;
            if (i == ly_focused) focused_visible = 1;
        } else {
            XUnmapWindow(ly_dpy, ly_clients[i]);
        }
    }
    if (!focused_visible) ly_focused = first_visible;
    XRaiseWindow(ly_dpy, ly_bar);
    XFlush(ly_dpy);
}

void wm_switch_ws(int64_t ws) {
    if (ws >= 0 && ws < 4 && ws != ly_cur_ws) {
        ly_cur_ws = ws;
        wm_sync_visibility();
    }
}

void wm_move_to_ws(int64_t ws) {
    if (ws >= 0 && ws < 4 && ly_focused >= 0 && ly_focused < ly_client_count) {
        ly_ws[ly_focused] = ws;
        wm_sync_visibility();
    }
}

void wm_focus_next(void) {
    int64_t vis = wm_ws_count(ly_cur_ws);
    if (vis == 0) return;
    for (int64_t step = 1; step <= ly_client_count; step++) {
        int64_t cand = (ly_focused + step) % ly_client_count;
        if (ly_ws[cand] == ly_cur_ws) {
            ly_focused = cand;
            return;
        }
    }
}

void wm_swap_master(void) {
    int64_t master_idx = wm_ws_client_idx(0);
    if (master_idx != -1 && ly_focused != -1 && master_idx != ly_focused) {
        Window tmp = ly_clients[master_idx];
        ly_clients[master_idx] = ly_clients[ly_focused];
        ly_clients[ly_focused] = tmp;
        ly_focused = master_idx;
    }
}

// 1=Map, 2=Destroy, 3=Alt+Enter, 4=Alt+Q, 5=Alt+J, 7=Alt+H, 8=Alt+L, 9=Alt+Space
// 10..13 = Switch WS 1..4, 20..23 = Move focused to WS 1..4
int64_t wm_next_event(void) {
    XNextEvent(ly_dpy, &ly_ev);
    if (ly_ev.type == MapRequest) {
        Window w = ly_ev.xmaprequest.window;
        if (w == ly_bar) return 0;
        for (int64_t i = 0; i < ly_client_count; i++) {
            if (ly_clients[i] == w) return 1;
        }
        if (ly_client_count < 256) {
            ly_clients[ly_client_count] = w;
            ly_ws[ly_client_count] = ly_cur_ws;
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
                    ly_ws[j] = ly_ws[j + 1];
                }
                ly_client_count--;
                wm_sync_visibility();
                return 2;
            }
        }
        return 0;
    }
    if (ly_ev.type == KeyPress) {
        KeySym sym = XLookupKeysym(&ly_ev.xkey, 0);
        int shift = (ly_ev.xkey.state & ShiftMask) != 0;
        if (sym == XK_Return) return 3;
        if (sym == XK_q)      return 4;
        if (sym == XK_j || sym == XK_k) return 5;
        if (sym == XK_h)      return 7;
        if (sym == XK_l)      return 8;
        if (sym == XK_space)  return 9;
        if (sym == XK_1) return shift ? 20 : 10;
        if (sym == XK_2) return shift ? 21 : 11;
        if (sym == XK_3) return shift ? 22 : 12;
        if (sym == XK_4) return shift ? 23 : 13;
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
    XRaiseWindow(ly_dpy, ly_bar);
    XFlush(ly_dpy);
}

void wm_draw_bar(const char* status_text) {
    int sw = DisplayWidth(ly_dpy, DefaultScreen(ly_dpy));
    XSetForeground(ly_dpy, ly_gc, 0x1E1E2E);
    XFillRectangle(ly_dpy, ly_bar, ly_gc, 0, 0, sw, ly_bar_h);

    // Draw workspace pills [1] [2] [3] [4]
    int x = 12;
    for (int64_t i = 0; i < 4; i++) {
        char label[16];
        snprintf(label, sizeof(label), i == ly_cur_ws ? "[%lld]" : " %lld ", (long long)(i + 1));
        XSetForeground(ly_dpy, ly_gc, i == ly_cur_ws ? 0x89B4FA : 0xA6ADC8);
        XDrawString(ly_dpy, ly_bar, ly_gc, x, 19, label, (int)strlen(label));
        x += 36;
    }

    // Draw status text + live clock on right
    time_t now = time(NULL);
    struct tm* t = localtime(&now);
    char right_buf[128];
    snprintf(right_buf, sizeof(right_buf), "%s  |  %02d:%02d", status_text, t->tm_hour, t->tm_min);
    int rx = sw - (int)(strlen(right_buf) * 6) - 16;
    if (rx < x + 10) rx = x + 10;
    XSetForeground(ly_dpy, ly_gc, 0xCDD6F4);
    XDrawString(ly_dpy, ly_bar, ly_gc, rx, 19, right_buf, (int)strlen(right_buf));
    XFlush(ly_dpy);
}

int64_t wm_parse_cfg_int(const char* text, const char* key, int64_t fallback) {
    const char* p = strstr(text, key);
    if (!p) return fallback;
    p += strlen(key);
    while (*p == ' ' || *p == '=') p++;
    int64_t val = atoll(p);
    return val > 0 ? val : fallback;
}

void wm_spawn_term(void) { system("aterm &"); }

void wm_kill_focused(void) {
    if (ly_focused >= 0 && ly_focused < ly_client_count) {
        XKillClient(ly_dpy, ly_clients[ly_focused]);
        XFlush(ly_dpy);
    }
}
