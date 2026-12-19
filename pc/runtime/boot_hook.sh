#!/bin/sh
# 词典笔小说阅读器 · 独立入口开机钩子
#
# 由 daemond 的包装脚本在开机时启动。只有 /mnt/app/novel/autostart 存在时
# 才动作：等原系统主程序 robot_run 起来后，自动启动阅读器并打开最近读过的书。
# 关闭独立入口（删除 autostart）后，这个脚本只留下日志、不做任何事。

PATH=/usr/sbin:/usr/bin:/sbin:/bin:/mnt/app/robot/tools
DIR=/mnt/app/novel
FLAG=$DIR/autostart
LOG=$DIR/boot.log

say() {
    echo "$(date '+%Y-%m-%d %H:%M:%S') $*" >> "$LOG"
}

[ -f "$FLAG" ] || exit 0
say "hook start uptime=$(cat /proc/uptime 2>/dev/null)"

proc_running() {
    ps 2>/dev/null | grep -v grep | grep -q "$1"
}

# Wait for the stock main app (robotd launches it after daemond).
i=0
while [ "$i" -lt 90 ]; do
    if pidof robot_run >/dev/null 2>&1; then
        break
    fi
    sleep 1
    i=$((i + 1))
done
if ! pidof robot_run >/dev/null 2>&1; then
    say "robot_run not found after ${i}s; giving up"
    exit 0
fi
say "robot_run pid=$(pidof robot_run) uptime=$(cat /proc/uptime 2>/dev/null)"

# Also let robot_run bring up its USB helpers (S99usb / adbd). If the reader
# freezes robot_run before they start, the screen works but the PC can no
# longer connect over USB while the reader is running.
i=0
while [ "$i" -lt 25 ]; do
    if proc_running S99usb && proc_running adbd; then
        break
    fi
    sleep 1
    i=$((i + 1))
done
say "usb helpers after ${i}s: S99usb=$(pidof S99usb 2>/dev/null) adbd=$(pidof adbd 2>/dev/null) uptime=$(cat /proc/uptime 2>/dev/null)"
sleep 2

[ -f "$FLAG" ] || { say "autostart disabled while waiting"; exit 0; }
if pidof reader >/dev/null 2>&1; then
    say "reader already running; skip"
    exit 0
fi

# Resume the most recently read book (newest .pos); otherwise show the shelf.
BOOK=""
LAST=$(ls -t "$DIR"/books/*.pos 2>/dev/null | head -n 1)
if [ -n "$LAST" ]; then
    ID=$(basename "$LAST" .pos)
    if [ -f "$DIR/books/$ID.txt" ]; then
        BOOK=$ID
    fi
fi

say "launching reader book=$BOOK uptime=$(cat /proc/uptime 2>/dev/null)"
if [ -n "$BOOK" ]; then
    "$DIR/reader" --daemon "$BOOK" >> "$LOG" 2>&1
else
    "$DIR/reader" --daemon >> "$LOG" 2>&1
fi
say "reader launch returned $? uptime=$(cat /proc/uptime 2>/dev/null)"
