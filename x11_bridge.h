#ifndef LULLABY_X11_BRIDGE_H
#define LULLABY_X11_BRIDGE_H

#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/extensions/shape.h>
#include <X11/keysym.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

#define LY_MAX_CLIENTS 256
#define LY_MAX_WS 4
#define LY_MAX_ZONES 64

/* Zone kinds for KDE-like clickable floating pill bar */
#define LY_ZONE_NONE     0
#define LY_ZONE_APPS     1
#define LY_ZONE_WS       2
#define LY_ZONE_LAYOUT   3
#define LY_ZONE_CLIENT   4
#define LY_ZONE_CLOSE    5
#define LY_ZONE_FLOAT    6
#define LY_ZONE_CORNER   7

typedef struct {
    int x;
    int w;
    int kind;
    int arg;
} LyBarZone;

static Display* ly_dpy = NULL;
static Window ly_root = 0;
static Window ly_bar = 0;
static GC ly_gc = 0;
static XEvent ly_ev;

static Window ly_clients[LY_MAX_CLIENTS];
static int64_t ly_ws[LY_MAX_CLIENTS];
static int64_t ly_floating[LY_MAX_CLIENTS];
static int ly_gx[LY_MAX_CLIENTS];
static int ly_gy[LY_MAX_CLIENTS];
static int ly_gw[LY_MAX_CLIENTS];
static int ly_gh[LY_MAX_CLIENTS];
static int ly_has_geom[LY_MAX_CLIENTS];

static int64_t ly_client_count = 0;
static int64_t ly_cur_ws = 0;
static int64_t ly_focused = -1;
static int64_t ly_fullscreen = 0;
static int64_t ly_layout = 0; /* 0=Dwindle (Hyprland BSP), 1=Master-Stack, 2=Monocle */

/* Theme & config (Catppuccin Mocha / Hyprland inspired) */
static int64_t ly_bar_h = 34;
static int64_t ly_bar_pad = 6;
static int64_t ly_border_w = 2;
static int64_t ly_corner_r = 12;
static int64_t ly_saved_corner_r = 12;
static unsigned long ly_col_bg       = 0x181825;
static unsigned long ly_col_surface  = 0x313244;
static unsigned long ly_col_overlay  = 0x45475A;
static unsigned long ly_col_text     = 0xCDD6F4;
static unsigned long ly_col_subtext  = 0xA6ADC8;
static unsigned long ly_col_blue     = 0x89B4FA;
static unsigned long ly_col_cyan     = 0x89DCEB;
static unsigned long ly_col_mauve    = 0xCBA6F7;
static unsigned long ly_col_red      = 0xF38BA8;
static unsigned long ly_col_green    = 0xA6E3A1;
static unsigned long ly_border_act   = 0x89DCEB;
static unsigned long ly_border_inact = 0x313244;
static int64_t ly_anim = 1;

static char ly_term_cmd[128] = "aterm";
static char ly_launcher_cmd[192] = "rofi -show drun";

static LyBarZone ly_zones[LY_MAX_ZONES];
static int ly_zone_count = 0;

/* Drag state for KDE/KWin-style Alt+Drag move/resize */
static int ly_dragging = 0;
static int ly_drag_btn = 0;
static int ly_drag_idx = -1;
static int ly_drag_rx = 0;
static int ly_drag_ry = 0;
static int ly_drag_wx = 0;
static int ly_drag_wy = 0;
static int ly_drag_ww = 0;
static int ly_drag_wh = 0;

static void ly_fill_round_rect(Drawable d, GC gc, int x, int y, int w, int h, int r, unsigned long col) {
    if (w <= 0 || h <= 0) return;
    if (r * 2 > h) r = h / 2;
    if (r * 2 > w) r = w / 2;
    if (r < 0) r = 0;
    XSetForeground(ly_dpy, gc, col);
    if (r == 0) {
        XFillRectangle(ly_dpy, d, gc, x, y, (unsigned int)w, (unsigned int)h);
        return;
    }
    XFillRectangle(ly_dpy, d, gc, x + r, y, (unsigned int)(w - 2 * r), (unsigned int)h);
    XFillRectangle(ly_dpy, d, gc, x, y + r, (unsigned int)w, (unsigned int)(h - 2 * r));
    int diam = r * 2;
    XFillArc(ly_dpy, d, gc, x, y, (unsigned int)diam, (unsigned int)diam, 90 * 64, 90 * 64);
    XFillArc(ly_dpy, d, gc, x + w - diam, y, (unsigned int)diam, (unsigned int)diam, 0, 90 * 64);
    XFillArc(ly_dpy, d, gc, x, y + h - diam, (unsigned int)diam, (unsigned int)diam, 180 * 64, 90 * 64);
    XFillArc(ly_dpy, d, gc, x + w - diam, y + h - diam, (unsigned int)diam, (unsigned int)diam, 270 * 64, 90 * 64);
}

static void ly_stroke_round_rect(Drawable d, GC gc, int x, int y, int w, int h, int r, unsigned long col) {
    if (w <= 2 || h <= 2) return;
    if (r * 2 > h) r = h / 2;
    if (r * 2 > w) r = w / 2;
    if (r < 0) r = 0;
    XSetForeground(ly_dpy, gc, col);
    int diam = r * 2;
    XDrawLine(ly_dpy, d, gc, x + r, y, x + w - r - 1, y);
    XDrawLine(ly_dpy, d, gc, x + r, y + h - 1, x + w - r - 1, y + h - 1);
    XDrawLine(ly_dpy, d, gc, x, y + r, x, y + h - r - 1);
    XDrawLine(ly_dpy, d, gc, x + w - 1, y + r, x + w - 1, y + h - r - 1);
    if (r > 0) {
        XDrawArc(ly_dpy, d, gc, x, y, (unsigned int)diam, (unsigned int)diam, 90 * 64, 90 * 64);
        XDrawArc(ly_dpy, d, gc, x + w - diam - 1, y, (unsigned int)diam, (unsigned int)diam, 0, 90 * 64);
        XDrawArc(ly_dpy, d, gc, x, y + h - diam - 1, (unsigned int)diam, (unsigned int)diam, 180 * 64, 90 * 64);
        XDrawArc(ly_dpy, d, gc, x + w - diam - 1, y + h - diam - 1, (unsigned int)diam, (unsigned int)diam, 270 * 64, 90 * 64);
    }
}

static void ly_add_zone(int x, int w, int kind, int arg) {
    if (ly_zone_count < LY_MAX_ZONES) {
        ly_zones[ly_zone_count].x = x;
        ly_zones[ly_zone_count].w = w;
        ly_zones[ly_zone_count].kind = kind;
        ly_zones[ly_zone_count].arg = arg;
        ly_zone_count++;
    }
}

static void ly_get_win_title(Window w, char* out, size_t cap) {
    if (cap == 0) return;
    out[0] = '\0';
    char* name = NULL;
    if (XFetchName(ly_dpy, w, &name) && name) {
        snprintf(out, cap, "%s", name);
        XFree(name);
    } else {
        XClassHint ch;
        if (XGetClassHint(ly_dpy, w, &ch)) {
            if (ch.res_class && ch.res_class[0]) {
                snprintf(out, cap, "%s", ch.res_class);
            } else if (ch.res_name && ch.res_name[0]) {
                snprintf(out, cap, "%s", ch.res_name);
            }
            if (ch.res_name) XFree(ch.res_name);
            if (ch.res_class) XFree(ch.res_class);
        }
    }
    if (out[0] == '\0') snprintf(out, cap, "window");
}

static int64_t ly_find_client(Window w) {
    for (int64_t i = 0; i < ly_client_count; i++) {
        if (ly_clients[i] == w) return i;
    }
    return -1;
}

static void ly_spawn_bg(const char* cmd) {
    if (!cmd || !cmd[0]) return;
    char buf[256];
    snprintf(buf, sizeof(buf), "%s &", cmd);
    (void)system(buf);
}

static Pixmap ly_make_round_mask(Drawable ref, int w, int h, int r) {
    if (w <= 0 || h <= 0) return None;
    if (r * 2 > w) r = w / 2;
    if (r * 2 > h) r = h / 2;
    if (r < 0) r = 0;
    Pixmap mask = XCreatePixmap(ly_dpy, ref, (unsigned int)w, (unsigned int)h, 1);
    if (!mask) return None;
    GC mgc = XCreateGC(ly_dpy, mask, 0, NULL);
    XSetForeground(ly_dpy, mgc, 0);
    XFillRectangle(ly_dpy, mask, mgc, 0, 0, (unsigned int)w, (unsigned int)h);
    XSetForeground(ly_dpy, mgc, 1);
    if (r == 0) {
        XFillRectangle(ly_dpy, mask, mgc, 0, 0, (unsigned int)w, (unsigned int)h);
    } else {
        int d = r * 2;
        XFillRectangle(ly_dpy, mask, mgc, r, 0, (unsigned int)(w - d), (unsigned int)h);
        XFillRectangle(ly_dpy, mask, mgc, 0, r, (unsigned int)w, (unsigned int)(h - d));
        XFillArc(ly_dpy, mask, mgc, 0, 0, (unsigned int)d, (unsigned int)d, 90 * 64, 90 * 64);
        XFillArc(ly_dpy, mask, mgc, w - d, 0, (unsigned int)d, (unsigned int)d, 0, 90 * 64);
        XFillArc(ly_dpy, mask, mgc, 0, h - d, (unsigned int)d, (unsigned int)d, 180 * 64, 90 * 64);
        XFillArc(ly_dpy, mask, mgc, w - d, h - d, (unsigned int)d, (unsigned int)d, 270 * 64, 90 * 64);
    }
    XFreeGC(ly_dpy, mgc);
    return mask;
}

static void ly_apply_window_shape(Window w, int inner_w, int inner_h, int bw, int r) {
    if (!ly_dpy || w == None || inner_w <= 0 || inner_h <= 0) return;
    if (r <= 0 || ly_fullscreen) {
        XShapeCombineMask(ly_dpy, w, ShapeBounding, 0, 0, None, ShapeSet);
        XShapeCombineMask(ly_dpy, w, ShapeClip, 0, 0, None, ShapeSet);
        return;
    }
    int outer_w = inner_w + bw * 2;
    int outer_h = inner_h + bw * 2;
    Pixmap bmask = ly_make_round_mask(w, outer_w, outer_h, r);
    if (bmask != None) {
        XShapeCombineMask(ly_dpy, w, ShapeBounding, -bw, -bw, bmask, ShapeSet);
        XFreePixmap(ly_dpy, bmask);
    }
    int inner_r = r - bw;
    if (inner_r < 0) inner_r = 0;
    Pixmap cmask = ly_make_round_mask(w, inner_w, inner_h, inner_r);
    if (cmask != None) {
        XShapeCombineMask(ly_dpy, w, ShapeClip, 0, 0, cmask, ShapeSet);
        XFreePixmap(ly_dpy, cmask);
    }
}

static void ly_shape_bar(void) {
    if (!ly_dpy || !ly_bar) return;
    int sw = DisplayWidth(ly_dpy, DefaultScreen(ly_dpy));
    int bw = sw - (int)(ly_bar_pad * 2);
    if (bw < 100) bw = sw;
    int r = ly_corner_r > 0 ? (int)(ly_corner_r < 10 ? ly_corner_r : 10) : 0;
    ly_apply_window_shape(ly_bar, bw, (int)ly_bar_h, 1, r);
}

int64_t wm_bar_height(void)  { return ly_fullscreen ? 0 : (ly_bar_h + ly_bar_pad); }
int64_t wm_cur_ws(void)      { return ly_cur_ws; }
int64_t wm_focused(void)     { return ly_focused; }
int64_t wm_get_layout(void)  { return ly_layout; }
int64_t wm_get_corner_r(void) { return ly_corner_r; }
int64_t wm_is_fullscreen(void) { return ly_fullscreen; }

void wm_set_theme(int64_t bar_h, int64_t bar_pad, int64_t border_w, int64_t col_act, int64_t col_inact, int64_t anim, int64_t layout, int64_t corner_r) {
    if (bar_h >= 24 && bar_h <= 56) ly_bar_h = bar_h;
    if (bar_pad >= 0 && bar_pad <= 24) ly_bar_pad = bar_pad;
    if (border_w >= 0 && border_w <= 8) ly_border_w = border_w;
    if (col_act > 0) ly_border_act = (unsigned long)col_act;
    if (col_inact > 0) ly_border_inact = (unsigned long)col_inact;
    ly_anim = anim ? 1 : 0;
    if (layout >= 0 && layout <= 2) ly_layout = layout;
    if (corner_r >= 0 && corner_r <= 28) {
        ly_corner_r = corner_r;
        if (corner_r > 0) ly_saved_corner_r = corner_r;
    }
    if (ly_dpy && ly_bar) {
        int sw = DisplayWidth(ly_dpy, DefaultScreen(ly_dpy));
        int bw = sw - (int)(ly_bar_pad * 2);
        if (bw < 100) bw = sw;
        XMoveResizeWindow(ly_dpy, ly_bar, (int)ly_bar_pad, (int)ly_bar_pad, (unsigned int)bw, (unsigned int)ly_bar_h);
        ly_shape_bar();
    }
}

void wm_toggle_corners(void) {
    if (ly_corner_r > 0) {
        ly_saved_corner_r = ly_corner_r;
        ly_corner_r = 0;
    } else {
        ly_corner_r = ly_saved_corner_r > 0 ? ly_saved_corner_r : 12;
    }
    ly_shape_bar();
    XFlush(ly_dpy);
}

void wm_set_cmds(const char* term, const char* launcher) {
    if (term && term[0]) snprintf(ly_term_cmd, sizeof(ly_term_cmd), "%s", term);
    if (launcher && launcher[0]) snprintf(ly_launcher_cmd, sizeof(ly_launcher_cmd), "%s", launcher);
}

static int ly_xerror(Display* d, XErrorEvent* e) {
    (void)d;
    fprintf(stderr, "LullabyWM XError: req=%d minor=%d code=%d\n", e->request_code, e->minor_code, e->error_code);
    fflush(stderr);
    return 0;
}

int64_t wm_init(void) {
    XSetErrorHandler(ly_xerror);
    ly_dpy = XOpenDisplay(NULL);
    if (!ly_dpy) return 0;
    ly_root = DefaultRootWindow(ly_dpy);
    XSelectInput(ly_dpy, ly_root, SubstructureRedirectMask | SubstructureNotifyMask | KeyPressMask);

    int sw = DisplayWidth(ly_dpy, DefaultScreen(ly_dpy));
    int bw = sw - (int)(ly_bar_pad * 2);
    if (bw < 100) bw = sw;
    ly_bar = XCreateSimpleWindow(ly_dpy, ly_root, (int)ly_bar_pad, (int)ly_bar_pad, (unsigned int)bw, (unsigned int)ly_bar_h, 1, ly_col_overlay, ly_col_bg);
    XSetWindowAttributes wa;
    wa.override_redirect = True;
    XChangeWindowAttributes(ly_dpy, ly_bar, CWOverrideRedirect, &wa);
    XSelectInput(ly_dpy, ly_bar, ButtonPressMask | ExposureMask);
    XMapWindow(ly_dpy, ly_bar);
    ly_gc = XCreateGC(ly_dpy, ly_bar, 0, NULL);

    KeySym keys[] = {
        XK_Return, XK_q, XK_j, XK_k, XK_h, XK_l, XK_space,
        XK_t, XK_f, XK_v, XK_d, XK_r, XK_c,
        XK_1, XK_2, XK_3, XK_4
    };
    int nkeys = (int)(sizeof(keys) / sizeof(keys[0]));
    for (int i = 0; i < nkeys; i++) {
        KeyCode kc = XKeysymToKeycode(ly_dpy, keys[i]);
        if (kc == 0) continue;
        XGrabKey(ly_dpy, kc, Mod1Mask, ly_root, True, GrabModeAsync, GrabModeAsync);
        if (keys[i] >= XK_1 && keys[i] <= XK_4) {
            XGrabKey(ly_dpy, kc, Mod1Mask | ShiftMask, ly_root, True, GrabModeAsync, GrabModeAsync);
        }
    }

    /* KDE/KWin-style Alt+Left-Drag (move) and Alt+Right-Drag (resize) */
    XGrabButton(ly_dpy, Button1, Mod1Mask, ly_root, True, ButtonPressMask | ButtonReleaseMask | PointerMotionMask, GrabModeAsync, GrabModeAsync, None, None);
    XGrabButton(ly_dpy, Button3, Mod1Mask, ly_root, True, ButtonPressMask | ButtonReleaseMask | PointerMotionMask, GrabModeAsync, GrabModeAsync, None, None);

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

int64_t wm_ws_tiled_count(int64_t ws) {
    int64_t c = 0;
    for (int64_t i = 0; i < ly_client_count; i++) {
        if (ly_ws[i] == ws && !ly_floating[i]) c++;
    }
    return c;
}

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

int64_t wm_ws_tiled_idx(int64_t k) {
    int64_t seen = 0;
    for (int64_t i = 0; i < ly_client_count; i++) {
        if (ly_ws[i] == ly_cur_ws && !ly_floating[i]) {
            if (seen == k) return i;
            seen++;
        }
    }
    return -1;
}

int64_t wm_is_floating(int64_t idx) {
    return (idx >= 0 && idx < ly_client_count) ? ly_floating[idx] : 0;
}

int64_t wm_get_client(int64_t idx) {
    return (idx >= 0 && idx < ly_client_count) ? (int64_t)ly_clients[idx] : 0;
}

void wm_cycle_layout(void) {
    ly_layout = (ly_layout + 1) % 3;
}

void wm_toggle_fullscreen(void) {
    ly_fullscreen = ly_fullscreen ? 0 : 1;
    if (ly_fullscreen) {
        XUnmapWindow(ly_dpy, ly_bar);
    } else {
        XMapWindow(ly_dpy, ly_bar);
        XRaiseWindow(ly_dpy, ly_bar);
    }
    XFlush(ly_dpy);
}

void wm_toggle_floating(void) {
    if (ly_focused < 0 || ly_focused >= ly_client_count) return;
    ly_floating[ly_focused] = ly_floating[ly_focused] ? 0 : 1;
    if (ly_floating[ly_focused]) {
        int sw = DisplayWidth(ly_dpy, DefaultScreen(ly_dpy));
        int sh = DisplayHeight(ly_dpy, DefaultScreen(ly_dpy));
        int fw = (sw * 60) / 100;
        int fh = (sh * 60) / 100;
        int fx = (sw - fw) / 2;
        int fy = (sh - fh) / 2;
        ly_gx[ly_focused] = fx;
        ly_gy[ly_focused] = fy;
        ly_gw[ly_focused] = fw;
        ly_gh[ly_focused] = fh;
        ly_has_geom[ly_focused] = 1;
        XMoveResizeWindow(ly_dpy, ly_clients[ly_focused], fx, fy, (unsigned int)fw, (unsigned int)fh);
        XRaiseWindow(ly_dpy, ly_clients[ly_focused]);
        if (!ly_fullscreen) XRaiseWindow(ly_dpy, ly_bar);
        XFlush(ly_dpy);
    }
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
    if (!ly_fullscreen) XRaiseWindow(ly_dpy, ly_bar);
    XFlush(ly_dpy);
}

void wm_switch_ws(int64_t ws) {
    if (ws >= 0 && ws < LY_MAX_WS && ws != ly_cur_ws) {
        ly_cur_ws = ws;
        ly_fullscreen = 0;
        XMapWindow(ly_dpy, ly_bar);
        wm_sync_visibility();
    }
}

void wm_move_to_ws(int64_t ws) {
    if (ws >= 0 && ws < LY_MAX_WS && ly_focused >= 0 && ly_focused < ly_client_count) {
        ly_ws[ly_focused] = ws;
        wm_sync_visibility();
    }
}

void wm_focus_next(void) {
    if (wm_ws_count(ly_cur_ws) == 0) return;
    if (ly_focused < 0 || ly_focused >= ly_client_count) {
        ly_focused = wm_ws_client_idx(0);
        return;
    }
    for (int64_t step = 1; step <= ly_client_count; step++) {
        int64_t cand = (ly_focused + step) % ly_client_count;
        if (ly_ws[cand] == ly_cur_ws) {
            ly_focused = cand;
            return;
        }
    }
}

void wm_focus_prev(void) {
    if (wm_ws_count(ly_cur_ws) == 0) return;
    if (ly_focused < 0 || ly_focused >= ly_client_count) {
        ly_focused = wm_ws_client_idx(0);
        return;
    }
    for (int64_t step = 1; step <= ly_client_count; step++) {
        int64_t cand = (ly_focused - step + ly_client_count) % ly_client_count;
        if (ly_ws[cand] == ly_cur_ws) {
            ly_focused = cand;
            return;
        }
    }
}

void wm_swap_master(void) {
    int64_t master_idx = wm_ws_tiled_idx(0);
    if (master_idx != -1 && ly_focused != -1 && master_idx != ly_focused && !ly_floating[ly_focused]) {
        Window tw = ly_clients[master_idx];
        int64_t tf = ly_floating[master_idx];
        int tx = ly_gx[master_idx], ty = ly_gy[master_idx], tww = ly_gw[master_idx], th = ly_gh[master_idx];
        int thg = ly_has_geom[master_idx];

        ly_clients[master_idx] = ly_clients[ly_focused];
        ly_floating[master_idx] = ly_floating[ly_focused];
        ly_gx[master_idx] = ly_gx[ly_focused];
        ly_gy[master_idx] = ly_gy[ly_focused];
        ly_gw[master_idx] = ly_gw[ly_focused];
        ly_gh[master_idx] = ly_gh[ly_focused];
        ly_has_geom[master_idx] = ly_has_geom[ly_focused];

        ly_clients[ly_focused] = tw;
        ly_floating[ly_focused] = tf;
        ly_gx[ly_focused] = tx;
        ly_gy[ly_focused] = ty;
        ly_gw[ly_focused] = tww;
        ly_gh[ly_focused] = th;
        ly_has_geom[ly_focused] = thg;

        ly_focused = master_idx;
    }
}

void wm_place(int64_t win, int64_t x, int64_t y, int64_t w, int64_t h, int64_t focused) {
    if (w < 24) w = 24;
    if (h < 24) h = 24;
    int bw = ly_fullscreen ? 0 : (int)ly_border_w;
    XSetWindowBorderWidth(ly_dpy, (Window)win, (unsigned int)bw);
    XSetWindowBorder(ly_dpy, (Window)win, focused ? ly_border_act : ly_border_inact);
    XMapWindow(ly_dpy, (Window)win);

    int64_t idx = ly_find_client((Window)win);
    int tx = (int)x, ty = (int)y, tw = (int)w, th = (int)h;
    if (ly_anim && idx >= 0 && ly_has_geom[idx]) {
        int sx = ly_gx[idx], sy = ly_gy[idx], sw = ly_gw[idx], sh = ly_gh[idx];
        int dx = abs(tx - sx), dy = abs(ty - sy), dw = abs(tw - sw), dh = abs(th - sh);
        if (dx + dy + dw + dh > 16) {
            const int steps = 5;
            for (int s = 1; s <= steps; s++) {
                float t = (float)s / (float)steps;
                float e = 1.0f - (1.0f - t) * (1.0f - t) * (1.0f - t); /* cubic ease-out */
                int cx = sx + (int)((float)(tx - sx) * e);
                int cy = sy + (int)((float)(ty - sy) * e);
                int cw = sw + (int)((float)(tw - sw) * e);
                int ch = sh + (int)((float)(th - sh) * e);
                if (cw < 24) cw = 24;
                if (ch < 24) ch = 24;
                XMoveResizeWindow(ly_dpy, (Window)win, cx, cy, (unsigned int)cw, (unsigned int)ch);
                XFlush(ly_dpy);
                usleep(9000);
            }
        }
    }

    XMoveResizeWindow(ly_dpy, (Window)win, tx, ty, (unsigned int)tw, (unsigned int)th);
    ly_apply_window_shape((Window)win, tw, th, bw, (int)ly_corner_r);
    if (idx >= 0) {
        ly_gx[idx] = tx;
        ly_gy[idx] = ty;
        ly_gw[idx] = tw;
        ly_gh[idx] = th;
        ly_has_geom[idx] = 1;
    }

    if (focused) {
        XSetInputFocus(ly_dpy, (Window)win, RevertToPointerRoot, CurrentTime);
        XRaiseWindow(ly_dpy, (Window)win);
    }
    if (!ly_fullscreen) XRaiseWindow(ly_dpy, ly_bar);
    XFlush(ly_dpy);
}

void wm_style_floating(int64_t idx, int64_t focused) {
    if (idx < 0 || idx >= ly_client_count) return;
    int bw = ly_fullscreen ? 0 : (int)ly_border_w;
    XSetWindowBorderWidth(ly_dpy, ly_clients[idx], (unsigned int)bw);
    XSetWindowBorder(ly_dpy, ly_clients[idx], focused ? ly_col_mauve : ly_border_inact);
    if (ly_has_geom[idx]) {
        ly_apply_window_shape(ly_clients[idx], ly_gw[idx], ly_gh[idx], bw, (int)ly_corner_r);
    }
    XRaiseWindow(ly_dpy, ly_clients[idx]);
    if (focused) {
        XSetInputFocus(ly_dpy, ly_clients[idx], RevertToPointerRoot, CurrentTime);
    }
    if (!ly_fullscreen) XRaiseWindow(ly_dpy, ly_bar);
    XFlush(ly_dpy);
}

void wm_spawn_term(void)     { ly_spawn_bg(ly_term_cmd); }
void wm_spawn_launcher(void) { ly_spawn_bg(ly_launcher_cmd); }

void wm_kill_focused(void) {
    if (ly_focused >= 0 && ly_focused < ly_client_count) {
        XKillClient(ly_dpy, ly_clients[ly_focused]);
        XFlush(ly_dpy);
    }
}

void wm_draw_bar(const char* status_text) {
    if (ly_fullscreen) return;
    int sw = DisplayWidth(ly_dpy, DefaultScreen(ly_dpy));
    int bw = sw - (int)(ly_bar_pad * 2);
    if (bw < 100) bw = sw;
    int bh = (int)ly_bar_h;
    int py = (bh - 22) / 2;
    int ty = bh / 2 + 4;

    ly_zone_count = 0;

    /* Bar background + subtle Hyprland accent bottom highlight */
    XSetForeground(ly_dpy, ly_gc, ly_col_bg);
    XFillRectangle(ly_dpy, ly_bar, ly_gc, 0, 0, (unsigned int)bw, (unsigned int)bh);
    XSetForeground(ly_dpy, ly_gc, ly_col_overlay);
    XDrawLine(ly_dpy, ly_bar, ly_gc, 0, bh - 1, bw, bh - 1);

    int x = 8;
    int pr = ly_corner_r > 0 ? 6 : 0;
    int wr = ly_corner_r > 0 ? 10 : 0;
    int rr = ly_corner_r > 0 ? 8 : 0;

    /* 1. KDE-style [ Apps ] launcher pill */
    int apps_w = 54;
    ly_fill_round_rect(ly_bar, ly_gc, x, py, apps_w, 22, pr, ly_col_surface);
    ly_stroke_round_rect(ly_bar, ly_gc, x, py, apps_w, 22, pr, ly_col_mauve);
    XSetForeground(ly_dpy, ly_gc, ly_col_mauve);
    XDrawString(ly_dpy, ly_bar, ly_gc, x + 15, ty, "Apps", 4);
    ly_add_zone(x, apps_w, LY_ZONE_APPS, 0);
    x += apps_w + 10;

    /* 2. Hyprland-style workspace pills [1] [2] [3] [4] */
    for (int64_t i = 0; i < LY_MAX_WS; i++) {
        int occ = wm_ws_count(i) > 0;
        int act = (i == ly_cur_ws);
        int pw = act ? 32 : 24;
        unsigned long bg = act ? ly_col_blue : (occ ? ly_col_surface : ly_col_bg);
        unsigned long fg = act ? ly_col_bg : (occ ? ly_col_text : ly_col_subtext);
        ly_fill_round_rect(ly_bar, ly_gc, x, py, pw, 22, wr, bg);
        if (!act && occ) {
            ly_stroke_round_rect(ly_bar, ly_gc, x, py, pw, 22, wr, ly_col_overlay);
        }
        char label[8];
        snprintf(label, sizeof(label), "%lld", (long long)(i + 1));
        XSetForeground(ly_dpy, ly_gc, fg);
        XDrawString(ly_dpy, ly_bar, ly_gc, x + (pw / 2) - 3, ty, label, (int)strlen(label));
        ly_add_zone(x, pw, LY_ZONE_WS, (int)i);
        x += pw + 5;
    }

    x += 6;

    /* 3. Layout badge pill (click to cycle DWN / MST / MON) */
    const char* ltag = (ly_layout == 0) ? "DWN" : (ly_layout == 1 ? "MST" : "MON");
    int lw = 38;
    ly_fill_round_rect(ly_bar, ly_gc, x, py, lw, 22, pr, ly_col_surface);
    XSetForeground(ly_dpy, ly_gc, ly_col_cyan);
    XDrawString(ly_dpy, ly_bar, ly_gc, x + 10, ty, ltag, 3);
    ly_add_zone(x, lw, LY_ZONE_LAYOUT, 0);
    x += lw + 6;

    /* 3b. Corner style badge pill (click or Alt+C to toggle CRV / SHP) */
    const char* ctag = (ly_corner_r > 0) ? "CRV" : "SHP";
    int cw = 38;
    ly_fill_round_rect(ly_bar, ly_gc, x, py, cw, 22, pr, ly_col_surface);
    XSetForeground(ly_dpy, ly_gc, ly_corner_r > 0 ? ly_col_green : ly_col_subtext);
    XDrawString(ly_dpy, ly_bar, ly_gc, x + 10, ty, ctag, 3);
    ly_add_zone(x, cw, LY_ZONE_CORNER, 0);
    x += cw + 10;

    /* Compute right-side status pill width first so taskbar knows its space */
    time_t now = time(NULL);
    struct tm* t = localtime(&now);
    const char* days[] = {"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"};
    char right_buf[160];
    const char* flt_tag = (ly_focused >= 0 && ly_focused < ly_client_count && ly_floating[ly_focused]) ? "FLT | " : "";
    snprintf(right_buf, sizeof(right_buf), "%s%s | %s %02d:%02d",
             flt_tag, status_text ? status_text : "", days[t->tm_wday % 7], t->tm_hour, t->tm_min);
    int close_w = (ly_focused >= 0 && ly_focused < ly_client_count) ? 26 : 0;
    int close_x = bw - 8 - close_w;
    int rpill_w = (int)strlen(right_buf) * 6 + 18;
    int rpill_x = (close_w > 0 ? close_x - 6 : bw - 8) - rpill_w;

    /* 4. KDE-style clickable Taskbar window pills in center */
    int avail_w = rpill_x - x - 12;
    int vis = (int)wm_ws_count(ly_cur_ws);
    if (vis > 0 && avail_w > 60) {
        int btn_w = (avail_w - (vis - 1) * 6) / vis;
        if (btn_w > 180) btn_w = 180;
        if (btn_w < 54) btn_w = 54;
        int tx = x;
        for (int64_t i = 0; i < ly_client_count; i++) {
            if (ly_ws[i] != ly_cur_ws) continue;
            if (tx + btn_w > rpill_x - 8) break;
            int act = (i == ly_focused);
            ly_fill_round_rect(ly_bar, ly_gc, tx, py, btn_w, 22, pr, act ? ly_col_surface : ly_col_bg);
            if (act) {
                /* Active KDE taskbar underline accent */
                XSetForeground(ly_dpy, ly_gc, ly_floating[i] ? ly_col_mauve : ly_col_cyan);
                XFillRectangle(ly_dpy, ly_bar, ly_gc, tx + 6, py + 20, (unsigned int)(btn_w - 12), 2);
            } else {
                ly_stroke_round_rect(ly_bar, ly_gc, tx, py, btn_w, 22, pr, ly_col_surface);
            }
            char title[64];
            ly_get_win_title(ly_clients[i], title, sizeof(title));
            int max_chars = (btn_w - 16) / 6;
            if (max_chars < 3) max_chars = 3;
            int tlen = (int)strlen(title);
            if (tlen > max_chars) {
                title[max_chars - 1] = '.';
                title[max_chars] = '\0';
                tlen = max_chars;
            }
            XSetForeground(ly_dpy, ly_gc, act ? ly_col_text : ly_col_subtext);
            XDrawString(ly_dpy, ly_bar, ly_gc, tx + 8, ty, title, tlen);
            ly_add_zone(tx, btn_w, LY_ZONE_CLIENT, (int)i);
            tx += btn_w + 6;
        }
    }

    /* 5. Right-side status & clock pill */
    if (rpill_x > x) {
        ly_fill_round_rect(ly_bar, ly_gc, rpill_x, py, rpill_w, 22, rr, ly_col_surface);
        XSetForeground(ly_dpy, ly_gc, ly_col_text);
        XDrawString(ly_dpy, ly_bar, ly_gc, rpill_x + 9, ty, right_buf, (int)strlen(right_buf));
    }

    /* 6. KDE-friendly clickable close [x] pill for focused window */
    if (close_w > 0) {
        ly_fill_round_rect(ly_bar, ly_gc, close_x, py, close_w, 22, pr, ly_col_surface);
        ly_stroke_round_rect(ly_bar, ly_gc, close_x, py, close_w, 22, pr, ly_col_red);
        XSetForeground(ly_dpy, ly_gc, ly_col_red);
        XDrawString(ly_dpy, ly_bar, ly_gc, close_x + 10, ty, "x", 1);
        ly_add_zone(close_x, close_w, LY_ZONE_CLOSE, 0);
    }

    XFlush(ly_dpy);
}

int64_t wm_parse_cfg_int(const char* text, const char* key, int64_t fallback) {
    if (!text || !key) return fallback;
    const char* p = strstr(text, key);
    while (p) {
        int at_start = (p == text || p[-1] == '\n' || p[-1] == '\r' || p[-1] == ' ');
        const char* after = p + strlen(key);
        if (at_start && (*after == '=' || *after == ' ')) {
            while (*after == ' ' || *after == '=') after++;
            int64_t val = atoll(after);
            return val >= 0 ? val : fallback;
        }
        p = strstr(after, key);
    }
    return fallback;
}

int64_t wm_parse_cfg_hex(const char* text, const char* key, int64_t fallback) {
    if (!text || !key) return fallback;
    const char* p = strstr(text, key);
    while (p) {
        int at_start = (p == text || p[-1] == '\n' || p[-1] == '\r' || p[-1] == ' ');
        const char* after = p + strlen(key);
        if (at_start && (*after == '=' || *after == ' ')) {
            while (*after == ' ' || *after == '=') after++;
            if (after[0] == '0' && (after[1] == 'x' || after[1] == 'X')) after += 2;
            char* endp = NULL;
            unsigned long v = strtoul(after, &endp, 16);
            if (endp != after) return (int64_t)v;
        }
        p = strstr(after, key);
    }
    return fallback;
}

const char* wm_parse_cfg_str(const char* text, const char* key, const char* fallback) {
    static char bufs[4][192];
    static int bidx = 0;
    char* out = bufs[bidx];
    bidx = (bidx + 1) % 4;
    if (!text || !key) return fallback ? fallback : "";
    const char* p = strstr(text, key);
    while (p) {
        int at_start = (p == text || p[-1] == '\n' || p[-1] == '\r' || p[-1] == ' ');
        const char* after = p + strlen(key);
        if (at_start && (*after == '=' || *after == ' ')) {
            while (*after == ' ' || *after == '=') after++;
            size_t i = 0;
            while (*after && *after != '\n' && *after != '\r' && i < 191) {
                out[i++] = *after++;
            }
            out[i] = '\0';
            return i > 0 ? out : (fallback ? fallback : "");
        }
        p = strstr(after, key);
    }
    return fallback ? fallback : "";
}

static int64_t ly_handle_bar_click(int mx) {
    for (int i = 0; i < ly_zone_count; i++) {
        LyBarZone z = ly_zones[i];
        if (mx >= z.x && mx <= z.x + z.w) {
            if (z.kind == LY_ZONE_APPS) {
                wm_spawn_launcher();
                return 0;
            }
            if (z.kind == LY_ZONE_WS) {
                wm_switch_ws(z.arg);
                return 35;
            }
            if (z.kind == LY_ZONE_LAYOUT) {
                wm_cycle_layout();
                return 35;
            }
            if (z.kind == LY_ZONE_CORNER) {
                wm_toggle_corners();
                return 35;
            }
            if (z.kind == LY_ZONE_CLIENT) {
                if (z.arg >= 0 && z.arg < ly_client_count) {
                    ly_focused = z.arg;
                    XRaiseWindow(ly_dpy, ly_clients[z.arg]);
                    XSetInputFocus(ly_dpy, ly_clients[z.arg], RevertToPointerRoot, CurrentTime);
                    return 35;
                }
                return 0;
            }
            if (z.kind == LY_ZONE_CLOSE) {
                wm_kill_focused();
                return 0;
            }
        }
    }
    return 0;
}

/*
 * Event codes returned to Lullaby:
 *   1=Map, 2=Destroy, 3=Alt+Enter, 4=Alt+Q, 5=Alt+J (next), 6=Alt+K (prev),
 *   7=Alt+H, 8=Alt+L, 9=Alt+Space, 10..13=Switch WS 1..4, 20..23=Move WS 1..4,
 *   30=Alt+T (cycle layout), 31=Alt+F (fullscreen), 32=Alt+V (float toggle),
 *   33=Alt+D (launcher), 34=Alt+R (reload config), 35=Bar action, 36=Drag done,
 *   37=Bar expose
 */
int64_t wm_next_event(void) {
    XNextEvent(ly_dpy, &ly_ev);
    if (getenv("LY_DEBUG")) {
        fprintf(stderr, "LY_EV type=%d win=0x%lx sub=0x%lx\n", ly_ev.type, (unsigned long)ly_ev.xany.window, (unsigned long)ly_ev.xbutton.subwindow);
        fflush(stderr);
    }

    if (ly_ev.type == Expose && ly_ev.xexpose.window == ly_bar) {
        return 37;
    }

    if (ly_ev.type == ButtonPress && ly_ev.xbutton.window == ly_bar) {
        return ly_handle_bar_click(ly_ev.xbutton.x);
    }

    if (ly_ev.type == ButtonPress && ly_ev.xbutton.subwindow != None && ly_ev.xbutton.subwindow != ly_bar) {
        int64_t idx = ly_find_client(ly_ev.xbutton.subwindow);
        if (idx >= 0) {
            ly_focused = idx;
            ly_floating[idx] = 1; /* KDE/Hyprland feel: Alt+Drag pops window to floating */
            XWindowAttributes attr;
            if (XGetWindowAttributes(ly_dpy, ly_clients[idx], &attr)) {
                ly_dragging = 1;
                ly_drag_btn = (int)ly_ev.xbutton.button;
                ly_drag_idx = (int)idx;
                ly_drag_rx = ly_ev.xbutton.x_root;
                ly_drag_ry = ly_ev.xbutton.y_root;
                ly_drag_wx = attr.x;
                ly_drag_wy = attr.y;
                ly_drag_ww = attr.width;
                ly_drag_wh = attr.height;
                XRaiseWindow(ly_dpy, ly_clients[idx]);
                if (!ly_fullscreen) XRaiseWindow(ly_dpy, ly_bar);
            }
        }
        return 0;
    }

    if (ly_ev.type == MotionNotify && ly_dragging && ly_drag_idx >= 0 && ly_drag_idx < ly_client_count) {
        int dx = ly_ev.xmotion.x_root - ly_drag_rx;
        int dy = ly_ev.xmotion.y_root - ly_drag_ry;
        if (ly_drag_btn == Button1) {
            int nx = ly_drag_wx + dx;
            int ny = ly_drag_wy + dy;
            XMoveWindow(ly_dpy, ly_clients[ly_drag_idx], nx, ny);
            ly_gx[ly_drag_idx] = nx;
            ly_gy[ly_drag_idx] = ny;
        } else if (ly_drag_btn == Button3) {
            int nw = ly_drag_ww + dx;
            int nh = ly_drag_wh + dy;
            if (nw < 80) nw = 80;
            if (nh < 60) nh = 60;
            XResizeWindow(ly_dpy, ly_clients[ly_drag_idx], (unsigned int)nw, (unsigned int)nh);
            ly_gw[ly_drag_idx] = nw;
            ly_gh[ly_drag_idx] = nh;
            ly_apply_window_shape(ly_clients[ly_drag_idx], nw, nh, ly_fullscreen ? 0 : (int)ly_border_w, (int)ly_corner_r);
        }
        ly_has_geom[ly_drag_idx] = 1;
        XFlush(ly_dpy);
        return 0;
    }

    if (ly_ev.type == ButtonRelease && ly_dragging) {
        ly_dragging = 0;
        ly_drag_idx = -1;
        return 36;
    }

    if (ly_ev.type == ConfigureRequest) {
        XConfigureRequestEvent* ev = &ly_ev.xconfigurerequest;
        XWindowChanges wc;
        wc.x = ev->x;
        wc.y = ev->y;
        wc.width = ev->width;
        wc.height = ev->height;
        wc.border_width = ev->border_width;
        wc.sibling = ev->above;
        wc.stack_mode = ev->detail;
        XConfigureWindow(ly_dpy, ev->window, (unsigned int)ev->value_mask, &wc);
        XSync(ly_dpy, False);
        return 0;
    }

    if (ly_ev.type == MapRequest) {
        Window w = ly_ev.xmaprequest.window;
        if (w == ly_bar) return 0;
        if (ly_find_client(w) >= 0) return 1;
        if (ly_client_count < LY_MAX_CLIENTS) {
            ly_clients[ly_client_count] = w;
            ly_ws[ly_client_count] = ly_cur_ws;
            ly_floating[ly_client_count] = 0;
            ly_has_geom[ly_client_count] = 0;
            ly_focused = ly_client_count;
            ly_client_count++;
        }
        return 1;
    }

    if (ly_ev.type == DestroyNotify) {
        Window w = ly_ev.xdestroywindow.window;
        int64_t i = ly_find_client(w);
        if (i >= 0) {
            for (int64_t j = i; j < ly_client_count - 1; j++) {
                ly_clients[j] = ly_clients[j + 1];
                ly_ws[j] = ly_ws[j + 1];
                ly_floating[j] = ly_floating[j + 1];
                ly_gx[j] = ly_gx[j + 1];
                ly_gy[j] = ly_gy[j + 1];
                ly_gw[j] = ly_gw[j + 1];
                ly_gh[j] = ly_gh[j + 1];
                ly_has_geom[j] = ly_has_geom[j + 1];
            }
            ly_client_count--;
            wm_sync_visibility();
            return 2;
        }
        return 0;
    }

    if (ly_ev.type == KeyPress) {
        KeySym sym = XLookupKeysym(&ly_ev.xkey, 0);
        int shift = (ly_ev.xkey.state & ShiftMask) != 0;
        if (sym == XK_Return) return 3;
        if (sym == XK_q)      return 4;
        if (sym == XK_j)      return 5;
        if (sym == XK_k)      return 6;
        if (sym == XK_h)      return 7;
        if (sym == XK_l)      return 8;
        if (sym == XK_space)  return 9;
        if (sym == XK_t)      return 30;
        if (sym == XK_f)      return 31;
        if (sym == XK_v)      return 32;
        if (sym == XK_d)      return 33;
        if (sym == XK_r)      return 34;
        if (sym == XK_c)      return 38;
        if (sym == XK_1) return shift ? 20 : 10;
        if (sym == XK_2) return shift ? 21 : 11;
        if (sym == XK_3) return shift ? 22 : 12;
        if (sym == XK_4) return shift ? 23 : 13;
    }

    return 0;
}

#endif
