#!/bin/sh
# novelreader-autostart
# 词典笔小说阅读器 · 独立入口包装脚本
#
# 原系统开机时会启动 /mnt/app/robot/tools/daemond；本脚本先让阅读器的开机
# 钩子在后台待命，再把进程交给原版 daemond（安装时备份为 daemond.stock）。
# 关闭独立入口时会恢复原版 daemond。原系统主程序 robot_run 不受影响。

/mnt/app/novel/boot_hook.sh >/dev/null 2>&1 &
exec /mnt/app/robot/tools/daemond.stock "$@"
