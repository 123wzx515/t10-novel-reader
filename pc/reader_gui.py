# -*- coding: utf-8 -*-
"""词典笔小说阅读器 · Windows 传书工具."""
from __future__ import annotations

import queue
import sys
import threading
import traceback
import tkinter as tk
from pathlib import Path
from tkinter import filedialog, messagebox, ttk

import core

# Palette shared with the device UI.
BG = "#F3ECDF"
CARD = "#FFFBF2"
INK = "#2C2620"
MUTED = "#8C7E6A"
LINE = "#DFD3BD"
ACCENT = "#4D6F5D"
ACCENT_DARK = "#3C594A"
SOFT = "#EEE4D1"
DANGER = "#9F4738"
DANGER_BG = "#F3E4DD"
GOOD_BG = "#E3EEE5"
GOOD_FG = "#3F6B53"
OFF_BG = "#EFE5D9"
OFF_FG = "#8C7A63"

FONT_UI = ("Microsoft YaHei UI", 10)
FONT_SMALL = ("Microsoft YaHei UI", 9)
FONT_BOLD = ("Microsoft YaHei UI", 10, "bold")
FONT_CARD = ("Microsoft YaHei UI", 12, "bold")
FONT_TITLE = ("Microsoft YaHei UI", 20, "bold")


class ReaderTool(tk.Tk):
    def __init__(self) -> None:
        super().__init__()
        self.title(core.APP_NAME)
        self.minsize(1000, 600)
        self.configure(bg=BG)
        # Place the window explicitly inside the visible screen. Tk's default
        # placement can push the bottom buttons off-screen on 1366x768 displays.
        sw, sh = self.winfo_screenwidth(), self.winfo_screenheight()
        w = min(1130, max(1000, sw - 60))
        h = min(660, max(600, sh - 80))
        x = max(16, (sw - w) // 2)
        y = max(16, (sh - h) // 2)
        self.geometry(f"{w}x{h}+{x}+{y}")
        try:
            self.iconname("词典笔小说阅读器")
        except Exception:
            pass

        self.store = core.LocalStore()
        self.local_books: list[core.LocalBook] = []
        self.remote_books: list[core.RemoteBook] = []
        self.device: core.Device | None = None
        self.device_state = ""  # device / unauthorized / offline / ""
        self.device_serial = ""
        self.busy = False
        self.auto_var = tk.BooleanVar(value=False)
        self.auto_check = None
        self._task_queue: queue.Queue = queue.Queue()
        self._task_done_cb = None
        self._task_err_cb = None

        self._build_style()
        self._build_ui()
        self._load_local()
        self.set_status("正在检测词典笔…")
        self.after(250, self._fix_window_position)
        self.after(750, self._fix_window_position)
        self.after(300, self.refresh_device)

    def _fix_window_position(self) -> None:
        """Center the real top-level window using physical pixels.

        Tk 9 on Windows can keep a window at its cascaded position even after
        geometry("WxH+X+Y"), which put the footer off-screen on 1536x864. Find
        the actual top-level HWND belonging to this process and move it with
        Win32; this is deterministic across DPI scaling.
        """
        try:
            import ctypes
            import os
            from ctypes import wintypes

            user32 = ctypes.windll.user32
            user32.GetWindowThreadProcessId.argtypes = [wintypes.HWND, ctypes.POINTER(wintypes.DWORD)]
            user32.GetWindowThreadProcessId.restype = wintypes.DWORD
            user32.IsWindowVisible.argtypes = [wintypes.HWND]
            user32.GetWindowTextLengthW.argtypes = [wintypes.HWND]
            user32.GetWindowTextW.argtypes = [wintypes.HWND, wintypes.LPWSTR, ctypes.c_int]
            user32.GetWindowRect.argtypes = [wintypes.HWND, ctypes.POINTER(wintypes.RECT)]
            user32.SetWindowPos.argtypes = [wintypes.HWND, wintypes.HWND, ctypes.c_int, ctypes.c_int,
                                            ctypes.c_int, ctypes.c_int, wintypes.UINT]
            WNDENUMPROC = ctypes.WINFUNCTYPE(wintypes.BOOL, wintypes.HWND, wintypes.LPARAM)
            my_pid = os.getpid()
            found: list[int] = []

            def enum_cb(hwnd, _lparam):
                pid = wintypes.DWORD()
                user32.GetWindowThreadProcessId(hwnd, ctypes.byref(pid))
                if pid.value != my_pid or not user32.IsWindowVisible(hwnd):
                    return True
                length = user32.GetWindowTextLengthW(hwnd)
                if length <= 0:
                    return True
                buf = ctypes.create_unicode_buffer(length + 1)
                user32.GetWindowTextW(hwnd, buf, length + 1)
                if buf.value == core.APP_NAME:
                    found.append(hwnd)
                    return False
                return True

            user32.EnumWindows(WNDENUMPROC(enum_cb), 0)
            if not found:
                return
            hwnd = found[0]
            rect = wintypes.RECT()
            if not user32.GetWindowRect(hwnd, ctypes.byref(rect)):
                return
            sw = user32.GetSystemMetrics(0)
            sh = user32.GetSystemMetrics(1)
            w = rect.right - rect.left
            h = rect.bottom - rect.top
            x = max(10, (sw - w) // 2)
            y = max(10, (sh - h) // 2)
            user32.SetWindowPos(hwnd, None, x, y, 0, 0, 0x0001 | 0x0004 | 0x0010)
        except Exception:
            pass

    # ------------------------------------------------------------------ style
    def _build_style(self) -> None:
        style = ttk.Style(self)
        try:
            style.theme_use("clam")
        except tk.TclError:
            pass
        style.configure(".", font=FONT_UI, background=BG, foreground=INK)
        style.configure("TButton", font=FONT_UI, padding=(12, 8), borderwidth=0,
                        focuscolor=BG, background=SOFT, foreground=INK)
        style.map("TButton",
                  background=[("disabled", "#F2ECDF"), ("pressed", "#DCCCB2"), ("active", "#E3D5BC")],
                  foreground=[("disabled", "#B6A996")])
        style.configure("Small.TButton", font=FONT_UI, padding=(10, 6), borderwidth=0,
                        focuscolor=CARD, background=SOFT, foreground=INK)
        style.map("Small.TButton",
                  background=[("disabled", "#F2ECDF"), ("pressed", "#DCCCB2"), ("active", "#E3D5BC")],
                  foreground=[("disabled", "#B6A996")])
        style.configure("Accent.TButton", font=FONT_UI, padding=(16, 9), borderwidth=0,
                        focuscolor=ACCENT, background=ACCENT, foreground=CARD)
        style.map("Accent.TButton",
                  background=[("disabled", "#B7C6BC"), ("pressed", ACCENT_DARK), ("active", ACCENT_DARK)],
                  foreground=[("disabled", "#F3EFE6")])
        style.configure("AccentSmall.TButton", font=FONT_UI, padding=(10, 6), borderwidth=0,
                        focuscolor=ACCENT, background=ACCENT, foreground=CARD)
        style.map("AccentSmall.TButton",
                  background=[("disabled", "#B7C6BC"), ("pressed", ACCENT_DARK), ("active", ACCENT_DARK)],
                  foreground=[("disabled", "#F3EFE6")])
        style.configure("Soft.TButton", font=FONT_UI, padding=(14, 9), borderwidth=0,
                        focuscolor=BG, background=SOFT, foreground=INK)
        style.map("Soft.TButton",
                  background=[("disabled", "#F2ECDF"), ("pressed", "#DCCCB2"), ("active", "#E3D5BC")],
                  foreground=[("disabled", "#B6A996")])
        style.configure("Ghost.TButton", font=FONT_UI, padding=(12, 8), borderwidth=0,
                        focuscolor=BG, background=BG, foreground="#5A4F3F")
        style.map("Ghost.TButton",
                  background=[("disabled", BG), ("pressed", "#E9DECA"), ("active", "#EDE3CF")],
                  foreground=[("disabled", "#BDB09C")])
        style.configure("SmallGhost.TButton", font=FONT_UI, padding=(9, 6), borderwidth=0,
                        focuscolor=CARD, background=CARD, foreground="#5A4F3F")
        style.map("SmallGhost.TButton",
                  background=[("disabled", CARD), ("pressed", "#EEE4D1"), ("active", "#F3EADB")],
                  foreground=[("disabled", "#BDB09C")])
        style.configure("Card.TCheckbutton", font=FONT_UI, background=CARD, foreground=INK,
                        focuscolor=CARD)
        style.map("Card.TCheckbutton",
                  background=[("active", CARD)],
                  foreground=[("disabled", "#B6A996")])
        style.configure("Treeview", background=CARD, fieldbackground=CARD, foreground=INK,
                        borderwidth=0, relief="flat", rowheight=34, font=FONT_UI)
        style.map("Treeview",
                  background=[("selected", "#DCE8DF")],
                  foreground=[("selected", INK)])
        style.configure("Treeview.Heading", background="#F1E8D8", foreground="#6B5D4A",
                        relief="flat", font=FONT_BOLD, padding=(10, 8), borderwidth=0)
        style.map("Treeview.Heading", background=[("active", "#EADFCB")])
        style.configure("Vertical.TScrollbar", troughcolor=CARD, background="#D8CBB6",
                        bordercolor=CARD, arrowcolor="#7D6E58", borderwidth=0)
        style.map("Vertical.TScrollbar", background=[("active", "#C9B99F")])

    # --------------------------------------------------------------------- UI
    def _build_ui(self) -> None:
        header = tk.Frame(self, bg=BG)
        header.pack(fill="x", padx=24, pady=(18, 8))
        left = tk.Frame(header, bg=BG)
        left.pack(side="left")
        tk.Label(left, text=core.APP_NAME, bg=BG, fg=INK, font=FONT_TITLE).pack(anchor="w")
        tk.Label(left, text="把本地 TXT 小说推送到词典笔，横屏阅读", bg=BG, fg=MUTED,
                 font=FONT_UI).pack(anchor="w", pady=(2, 0))
        right = tk.Frame(header, bg=BG)
        right.pack(side="right")
        self.device_badge = tk.Label(right, text="○ 正在检测词典笔…", bg=OFF_BG, fg=OFF_FG,
                                     font=FONT_UI, padx=13, pady=7)
        self.device_badge.pack(side="left")
        self.refresh_btn = ttk.Button(right, text="刷新", style="Ghost.TButton",
                                      command=self.refresh_device)
        self.refresh_btn.pack(side="left", padx=(8, 0))

        main = tk.Frame(self, bg=BG)
        main.pack(fill="both", expand=True, padx=24, pady=(10, 6))
        main.grid_columnconfigure(0, weight=1, uniform="col")
        main.grid_columnconfigure(1, weight=1, uniform="col")
        main.grid_rowconfigure(0, weight=1)
        self._build_local_card(main)
        self._build_remote_card(main)

        footer = tk.Frame(self, bg=BG)
        footer.pack(fill="x", padx=24, pady=(4, 16))
        self.status_var = tk.StringVar(value="准备就绪")
        self.status_label = tk.Label(footer, textvariable=self.status_var, bg=BG, fg=MUTED,
                                     font=FONT_UI, anchor="w", justify="left")
        self.status_label.pack(side="left", fill="x", expand=True)
        actions = tk.Frame(footer, bg=BG)
        actions.pack(side="right")
        self.btn_push_read = ttk.Button(actions, text="推送并开始阅读", style="Accent.TButton",
                                        command=self.on_push_read)
        self.btn_push_read.pack(side="right")
        self.btn_push = ttk.Button(actions, text="仅推送", style="Soft.TButton",
                                   command=self.on_push_only)
        self.btn_push.pack(side="right", padx=(0, 8))
        self.btn_shelf = ttk.Button(actions, text="打开书架", style="Soft.TButton",
                                    command=self.on_open_shelf)
        self.btn_shelf.pack(side="right", padx=(0, 8))
        self.btn_stop = ttk.Button(actions, text="退出阅读器", style="Ghost.TButton",
                                   command=self.on_stop)
        self.btn_stop.pack(side="right", padx=(0, 6))

    def _card(self, parent: tk.Widget, column: int) -> tk.Frame:
        card = tk.Frame(parent, bg=CARD, highlightbackground=LINE, highlightthickness=1)
        card.grid(row=0, column=column, sticky="nsew", padx=(0, 8) if column == 0 else (8, 0))
        return card

    def _build_local_card(self, parent: tk.Widget) -> None:
        card = self._card(parent, 0)
        head = tk.Frame(card, bg=CARD)
        head.pack(fill="x", padx=14, pady=(12, 8))
        tk.Label(head, text="电脑上的书", bg=CARD, fg=INK, font=FONT_CARD).pack(side="left")
        self.local_count = tk.Label(head, text="", bg=CARD, fg=MUTED, font=FONT_SMALL)
        self.local_count.pack(side="left", padx=(8, 0))
        toolbar = tk.Frame(head, bg=CARD)
        toolbar.pack(side="right")
        self.add_btn = ttk.Button(toolbar, text="添加 TXT", style="AccentSmall.TButton",
                                  command=self.on_add)
        self.add_btn.pack(side="left", padx=(0, 6))
        self.edit_btn = ttk.Button(toolbar, text="编辑", style="SmallGhost.TButton",
                                   command=self.on_edit)
        self.edit_btn.pack(side="left", padx=(0, 4))
        self.remove_local_btn = ttk.Button(toolbar, text="移除", style="SmallGhost.TButton",
                                           command=self.on_remove_local)
        self.remove_local_btn.pack(side="left")

        wrap = tk.Frame(card, bg=CARD)
        wrap.pack(fill="both", expand=True, padx=12, pady=(0, 12))
        cols = ("title", "author", "chars", "status")
        self.local_tree = ttk.Treeview(wrap, columns=cols, show="headings", selectmode="extended")
        for key, label, width, anchor, stretch in (
            ("title", "书名", 220, "w", True),
            ("author", "作者", 90, "w", False),
            ("chars", "字数", 62, "e", False),
            ("status", "状态", 74, "w", False),
        ):
            self.local_tree.heading(key, text=label, anchor=anchor)
            self.local_tree.column(key, width=width, minwidth=width, anchor=anchor, stretch=stretch)
        self.local_tree.pack(side="left", fill="both", expand=True)
        sb = ttk.Scrollbar(wrap, orient="vertical", command=self.local_tree.yview)
        sb.pack(side="right", fill="y")
        self.local_tree.configure(yscrollcommand=sb.set)
        self.local_tree.bind("<<TreeviewSelect>>", self._on_select)
        self.local_tree.bind("<Double-1>", lambda e: self.on_edit())
        self.local_empty = tk.Label(wrap, text="还没有导入小说\n点击右上角“添加 TXT”开始",
                                    bg=CARD, fg=MUTED, font=FONT_UI, justify="center")
        self.local_empty.place(relx=0.5, rely=0.52, anchor="center")

    def _build_remote_card(self, parent: tk.Widget) -> None:
        card = self._card(parent, 1)
        head = tk.Frame(card, bg=CARD)
        head.pack(fill="x", padx=14, pady=(12, 8))
        tk.Label(head, text="词典笔书架", bg=CARD, fg=INK, font=FONT_CARD).pack(side="left")
        self.remote_count = tk.Label(head, text="", bg=CARD, fg=MUTED, font=FONT_SMALL)
        self.remote_count.pack(side="left", padx=(8, 0))
        toolbar = tk.Frame(head, bg=CARD)
        toolbar.pack(side="right")
        self.remote_open_btn = ttk.Button(toolbar, text="打开阅读", style="AccentSmall.TButton",
                                          command=self.on_remote_open)
        self.remote_open_btn.pack(side="left", padx=(0, 6))
        self.remote_delete_btn = ttk.Button(toolbar, text="从笔上删除", style="SmallGhost.TButton",
                                            command=self.on_remote_delete)
        self.remote_delete_btn.pack(side="left")

        wrap = tk.Frame(card, bg=CARD)
        wrap.pack(fill="both", expand=True, padx=12, pady=(0, 12))
        cols = ("title", "author", "progress", "chars")
        self.remote_tree = ttk.Treeview(wrap, columns=cols, show="headings", selectmode="extended")
        for key, label, width, anchor, stretch in (
            ("title", "书名", 220, "w", True),
            ("author", "作者", 90, "w", False),
            ("progress", "进度", 96, "w", False),
            ("chars", "字数", 62, "e", False),
        ):
            self.remote_tree.heading(key, text=label, anchor=anchor)
            self.remote_tree.column(key, width=width, minwidth=width, anchor=anchor, stretch=stretch)
        self.remote_tree.pack(side="left", fill="both", expand=True)
        sb = ttk.Scrollbar(wrap, orient="vertical", command=self.remote_tree.yview)
        sb.pack(side="right", fill="y")
        self.remote_tree.configure(yscrollcommand=sb.set)
        self.remote_tree.bind("<<TreeviewSelect>>", self._on_select)
        self.remote_tree.bind("<Double-1>", lambda e: self.on_remote_open())
        self.remote_empty = tk.Label(wrap, text="连接词典笔后显示书架",
                                     bg=CARD, fg=MUTED, font=FONT_UI, justify="center")
        self.remote_empty.place(relx=0.5, rely=0.52, anchor="center")

        auto_row = tk.Frame(card, bg=CARD)
        auto_row.pack(fill="x", padx=14, pady=(0, 10))
        self.auto_check = ttk.Checkbutton(
            auto_row,
            text="开机自动进入阅读器（重启生效，续读上次的书）",
            variable=self.auto_var,
            command=self.on_toggle_autostart,
            style="Card.TCheckbutton",
        )
        self.auto_check.pack(side="left")

    # ------------------------------------------------------------- status/badge
    def set_status(self, text: str) -> None:
        self.status_var.set(text)

    def set_badge(self, text: str, connected: bool | None = None) -> None:
        if connected is True:
            bg, fg = GOOD_BG, GOOD_FG
        elif connected is False:
            bg, fg = OFF_BG, OFF_FG
        else:
            bg, fg = OFF_BG, OFF_FG
        self.device_badge.configure(text=text, bg=bg, fg=fg)

    # ------------------------------------------------------------- task runner
    def run_task(self, description: str, fn, on_ok, on_err=None) -> None:
        if self.busy:
            return
        self.busy = True
        self.set_status(description)
        self._update_actions()
        q: queue.Queue = queue.Queue()

        def worker() -> None:
            try:
                q.put(("ok", fn()))
            except Exception as exc:  # noqa: BLE001 - shown to the user
                q.put(("err", exc))

        threading.Thread(target=worker, daemon=True).start()
        self._task_queue = q
        self._task_done_cb = on_ok
        self._task_err_cb = on_err
        self.after(80, self._poll_task)

    def _poll_task(self) -> None:
        try:
            kind, payload = self._task_queue.get_nowait()
        except queue.Empty:
            self.after(80, self._poll_task)
            return
        self.busy = False
        try:
            if kind == "err":
                if self._task_err_cb is not None:
                    self._task_err_cb(payload)
                else:
                    self._show_error(payload)
            elif self._task_done_cb is not None:
                self._task_done_cb(payload)
        finally:
            self._update_actions()

    def _show_error(self, exc: Exception) -> None:
        text = str(exc) or exc.__class__.__name__
        self.set_status("操作失败。")
        messagebox.showerror("操作失败", text, parent=self)

    # ------------------------------------------------------------ data refresh
    def _load_local(self) -> None:
        self.local_books = sorted(self.store.books, key=lambda b: b.added, reverse=True)
        self._refresh_local()

    def _remote_map(self) -> dict[str, core.RemoteBook]:
        return {b.id: b for b in self.remote_books}

    def _local_status(self, book: core.LocalBook) -> str:
        if self.device is None:
            return "—"
        remote = self._remote_map().get(book.id)
        if remote is None:
            return "未推送"
        if remote.title != book.title or remote.author != book.author or remote.chars != book.chars:
            return "需更新"
        return "已推送"

    def _refresh_local(self) -> None:
        selected = set(self.local_tree.selection())
        for iid in self.local_tree.get_children():
            self.local_tree.delete(iid)
        for b in self.local_books:
            self.local_tree.insert("", "end", iid=b.id, values=(
                b.title, b.author or "—", core.format_chars(b.chars), self._local_status(b),
            ))
        for iid in selected:
            if self.local_tree.exists(iid):
                self.local_tree.selection_add(iid)
        self.local_count.configure(text=f"共 {len(self.local_books)} 本")
        if self.local_books:
            self.local_empty.place_forget()
        else:
            self.local_empty.place(relx=0.5, rely=0.52, anchor="center")
        self._update_actions()

    def _refresh_remote(self) -> None:
        selected = set(self.remote_tree.selection())
        for iid in self.remote_tree.get_children():
            self.remote_tree.delete(iid)
        for b in self.remote_books:
            self.remote_tree.insert("", "end", iid=b.id, values=(
                b.title, b.author or "—", core.format_progress(b), core.format_chars(b.chars),
            ))
        for iid in selected:
            if self.remote_tree.exists(iid):
                self.remote_tree.selection_add(iid)
        self.remote_count.configure(text=f"共 {len(self.remote_books)} 本")
        if self.remote_books:
            self.remote_empty.place_forget()
        else:
            text = "连接词典笔后显示书架" if self.device is None else "词典笔上还没有书\n从左侧选择小说推送过去"
            self.remote_empty.configure(text=text)
            self.remote_empty.place(relx=0.5, rely=0.52, anchor="center")
        self._update_actions()

    def _selected_local_ids(self) -> list[str]:
        chosen = set(self.local_tree.selection())
        return [b.id for b in self.local_books if b.id in chosen]

    def _selected_remote_ids(self) -> list[str]:
        chosen = set(self.remote_tree.selection())
        return [b.id for b in self.remote_books if b.id in chosen]

    def _on_select(self, _event=None) -> None:
        self._update_actions()

    def _update_actions(self) -> None:
        busy = self.busy
        connected = self.device is not None
        local_sel = self._selected_local_ids()
        remote_sel = self._selected_remote_ids()

        def set_enabled(btn: ttk.Button, enabled: bool) -> None:
            if enabled:
                btn.state(["!disabled"])
            else:
                btn.state(["disabled"])

        set_enabled(self.refresh_btn, not busy)
        set_enabled(self.add_btn, not busy)
        set_enabled(self.edit_btn, not busy and len(local_sel) == 1)
        set_enabled(self.remove_local_btn, not busy and len(local_sel) >= 1)
        set_enabled(self.btn_push, not busy and connected and len(local_sel) >= 1)
        set_enabled(self.btn_push_read, not busy and connected and len(local_sel) >= 1)
        set_enabled(self.remote_open_btn, not busy and connected and len(remote_sel) == 1)
        set_enabled(self.remote_delete_btn, not busy and connected and len(remote_sel) >= 1)
        set_enabled(self.btn_shelf, not busy and connected)
        set_enabled(self.btn_stop, not busy and connected)
        if self.auto_check is not None:
            self.auto_check.state(["!disabled"] if (not busy and connected) else ["disabled"])

    # ---------------------------------------------------------------- device ops
    def refresh_device(self) -> None:
        if self.busy:
            return
        self.set_badge("◌ 正在检测…", None)
        self.set_status("正在检测词典笔…")

        def work():
            serial, state = core.detect_device()
            if state != "device":
                return {"serial": serial, "state": state, "device": None, "books": [], "version": "",
                        "auto_on": False}
            dev = core.Device(serial)
            version = dev.ensure_runtime()
            books, _ = dev.fetch_library()
            auto_on = dev.autostart_enabled()
            return {"serial": serial, "state": state, "device": dev, "books": books, "version": version,
                    "auto_on": auto_on}

        def ok(res):
            self.device_serial = res["serial"] or ""
            self.device_state = res["state"]
            self.auto_var.set(bool(res.get("auto_on")))
            if res["state"] == "device" and res["device"] is not None:
                self.device = res["device"]
                self.remote_books = res["books"]
                self.set_badge(f"● 已连接 · {self.device_serial}", True)
                status = f"词典笔已连接，阅读器 v{core.READER_VERSION} 就绪。"
                if res.get("auto_on"):
                    status += "独立入口已开启（重启后自动进入阅读器）。"
                self.set_status(status)
            else:
                self.device = None
                self.remote_books = []
                if self.device_state == "unauthorized":
                    self.set_badge("● 已连接但未授权", False)
                    self.set_status("词典笔尚未授权 ADB 调试：请在笔上确认“允许 USB 调试”。")
                elif self.device_state in ("offline", "bootloader", "recovery", "sideload"):
                    self.set_badge("○ 词典笔状态异常", False)
                    self.set_status("词典笔处于离线/异常状态，请重新插拔 USB 或重启词典笔。")
                else:
                    self.set_badge("○ 未检测到词典笔", False)
                    self.set_status("未检测到词典笔。请用 USB 连接，并确认 ADB 调试已开启。")
            self._refresh_remote()
            self._refresh_local()

        def err(exc):
            self.device = None
            self.remote_books = []
            self.auto_var.set(False)
            self.set_badge("○ 未检测到词典笔", False)
            self._refresh_remote()
            self._refresh_local()
            self.set_status(f"连接词典笔失败：{exc}")

        self.run_task("正在检测词典笔…", work, ok, err)

    def on_add(self) -> None:
        if self.busy:
            return
        paths = filedialog.askopenfilenames(
            parent=self, title="选择 TXT 小说",
            filetypes=[("TXT 文本", "*.txt"), ("所有文件", "*.*")],
        )
        if not paths:
            return
        added = 0
        warnings: list[str] = []
        errors: list[str] = []
        self.configure(cursor="watch")
        self.update_idletasks()
        try:
            for path in paths:
                try:
                    book, info = self.store.add_txt(path)
                    added += 1
                    if info.get("warning"):
                        warnings.append(f"{Path(path).name}：{info['warning']}")
                except Exception as exc:  # noqa: BLE001
                    errors.append(f"{Path(path).name}：{exc}")
        finally:
            self.configure(cursor="")
        self._load_local()
        if added:
            self.set_status(f"已导入 {added} 本小说，编码已自动识别。")
        if errors:
            messagebox.showerror("部分文件导入失败", "\n".join(errors), parent=self)
        elif warnings:
            messagebox.showwarning("编码提示", "\n".join(warnings), parent=self)

    def on_edit(self) -> None:
        ids = self._selected_local_ids()
        if len(ids) != 1:
            return
        book = self.store.get(ids[0])
        if book is None:
            return
        self._edit_dialog(book)

    def _edit_dialog(self, book: core.LocalBook) -> None:
        dlg = tk.Toplevel(self)
        dlg.title("编辑书籍信息")
        dlg.configure(bg=BG)
        dlg.resizable(False, False)
        dlg.transient(self)
        try:
            dlg.grab_set()
        except tk.TclError:
            pass
        body = tk.Frame(dlg, bg=BG)
        body.pack(padx=22, pady=18)
        tk.Label(body, text="书名", bg=BG, fg=INK, font=FONT_UI).grid(row=0, column=0, sticky="w", pady=(0, 8))
        tk.Label(body, text="作者", bg=BG, fg=INK, font=FONT_UI).grid(row=1, column=0, sticky="w")
        title_var = tk.StringVar(value=book.title)
        author_var = tk.StringVar(value=book.author)
        title_entry = tk.Entry(body, textvariable=title_var, width=38, font=FONT_UI, bg=CARD, fg=INK,
                               relief="flat", highlightthickness=1, highlightbackground=LINE,
                               highlightcolor=ACCENT, insertbackground=INK)
        title_entry.grid(row=0, column=1, sticky="ew", padx=(12, 0), pady=(0, 8), ipady=5)
        author_entry = tk.Entry(body, textvariable=author_var, width=38, font=FONT_UI, bg=CARD, fg=INK,
                                relief="flat", highlightthickness=1, highlightbackground=LINE,
                                highlightcolor=ACCENT, insertbackground=INK)
        author_entry.grid(row=1, column=1, sticky="ew", padx=(12, 0), ipady=5)
        btns = tk.Frame(body, bg=BG)
        btns.grid(row=2, column=0, columnspan=2, sticky="e", pady=(16, 0))

        def cancel() -> None:
            dlg.destroy()

        def save() -> None:
            self.store.update(book.id, title_var.get(), author_var.get())
            dlg.destroy()
            self._load_local()
            self.set_status("书籍信息已更新。")

        ttk.Button(btns, text="取消", style="Soft.TButton", command=cancel).pack(side="right", padx=(8, 0))
        ttk.Button(btns, text="保存", style="Accent.TButton", command=save).pack(side="right")
        dlg.bind("<Return>", lambda e: save())
        dlg.bind("<Escape>", lambda e: cancel())
        dlg.update_idletasks()
        x = self.winfo_rootx() + (self.winfo_width() - dlg.winfo_width()) // 2
        y = self.winfo_rooty() + (self.winfo_height() - dlg.winfo_height()) // 2
        dlg.geometry(f"+{max(0, x)}+{max(0, y)}")
        title_entry.focus_set()
        title_entry.select_range(0, "end")
        self.wait_window(dlg)

    def on_remove_local(self) -> None:
        ids = self._selected_local_ids()
        if not ids:
            return
        titles = [b.title for b in self.local_books if b.id in set(ids)]
        msg = "从电脑端列表中移除：\n\n" + "\n".join("· " + t for t in titles)
        msg += "\n\n（不会删除词典笔上的书）"
        if not messagebox.askyesno("移除本地书籍", msg, parent=self):
            return
        self.store.remove(ids)
        self._load_local()
        self.set_status(f"已从电脑端移除 {len(ids)} 本小说。")

    def on_push_only(self) -> None:
        ids = self._selected_local_ids()
        if not ids or self.device is None:
            return
        dev = self.device
        titles = [b.title for b in self.local_books if b.id in set(ids)]

        def work():
            dev.ensure_runtime()
            return core.push_books(dev, self.store, ids)

        def ok(remote):
            self.remote_books = remote
            self._refresh_remote()
            self._refresh_local()
            self.set_status(f"已推送 {len(ids)} 本到词典笔：" + "、".join(titles))

        self.run_task("正在推送到词典笔…", work, ok)

    def on_push_read(self) -> None:
        ids = self._selected_local_ids()
        if not ids or self.device is None:
            return
        dev = self.device
        first_id = ids[0]
        titles = [b.title for b in self.local_books if b.id in set(ids)]
        first_title = next((b.title for b in self.local_books if b.id == first_id), "")

        def work():
            dev.ensure_runtime()
            remote = core.push_books(dev, self.store, ids)
            dev.launch(first_id)
            return remote

        def ok(remote):
            self.remote_books = remote
            self._refresh_remote()
            self._refresh_local()
            self.set_status(f"已推送 {len(ids)} 本，并在词典笔上打开《{first_title}》。")

        self.run_task("正在推送并启动阅读器…", work, ok)

    def on_remote_open(self) -> None:
        ids = self._selected_remote_ids()
        if len(ids) != 1 or self.device is None:
            return
        dev = self.device
        book_id = ids[0]
        title = next((b.title for b in self.remote_books if b.id == book_id), "")

        def work():
            dev.launch(book_id)
            return True

        def ok(_):
            self.set_status(f"已在词典笔上打开《{title}》；阅读时点屏幕左/右侧翻页，点中间打开菜单。")

        self.run_task("正在打开阅读器…", work, ok)

    def on_remote_delete(self) -> None:
        ids = self._selected_remote_ids()
        if not ids or self.device is None:
            return
        titles = [b.title for b in self.remote_books if b.id in set(ids)]
        msg = "从词典笔上删除：\n\n" + "\n".join("· " + t for t in titles) + "\n\n阅读进度也会一起删除。"
        if not messagebox.askyesno("删除词典笔上的书", msg, parent=self):
            return
        dev = self.device

        def work():
            return core.remove_remote_books(dev, ids)

        def ok(remote):
            self.remote_books = remote
            self._refresh_remote()
            self._refresh_local()
            self.set_status(f"已从词典笔删除 {len(ids)} 本小说。")

        self.run_task("正在从词典笔删除…", work, ok)

    def on_open_shelf(self) -> None:
        if self.device is None:
            return
        dev = self.device

        def work():
            dev.ensure_runtime()
            dev.launch("")
            return True

        def ok(_):
            self.set_status("已在词典笔上打开书架。")

        self.run_task("正在打开书架…", work, ok)

    def on_stop(self) -> None:
        if self.device is None:
            return
        dev = self.device

        def work():
            dev.stop()
            books, _ = dev.fetch_library()
            return books

        def ok(books):
            self.remote_books = books
            self._refresh_remote()
            self._refresh_local()
            self.set_status("已退出阅读器，词典笔已恢复原系统。")

        self.run_task("正在退出阅读器…", work, ok)

    def on_toggle_autostart(self) -> None:
        if self.busy or self.device is None:
            self.auto_var.set(not self.auto_var.get())
            return
        want = bool(self.auto_var.get())
        dev = self.device

        def work():
            if want:
                dev.install_autostart()
            else:
                dev.remove_autostart()
            return dev.autostart_enabled()

        def ok(state):
            self.auto_var.set(bool(state))
            if state:
                self.set_status(
                    "独立入口已开启：重启词典笔后会自动进入阅读器，并续读上次的书；"
                    "在阅读器里退出会回到原系统。"
                )
            else:
                self.set_status("独立入口已关闭：重启词典笔后回到原系统。")

        def err(exc):
            try:
                self.auto_var.set(dev.autostart_enabled())
            except Exception:
                self.auto_var.set(not want)
            self._show_error(exc)

        self.run_task("正在开启独立入口…" if want else "正在关闭独立入口…", work, ok, err)


def main() -> None:
    try:
        import ctypes
        ctypes.windll.shcore.SetProcessDpiAwareness(1)
    except Exception:
        pass
    try:
        app = ReaderTool()
    except Exception:
        traceback.print_exc()
        try:
            messagebox.showerror("启动失败", traceback.format_exc())
        except Exception:
            pass
        raise
    app.mainloop()


if __name__ == "__main__":
    main()
