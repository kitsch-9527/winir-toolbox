# starlark/lib/logfile.star — 采集文件日志工具（通用，供后续所有 playbook）
#
# 约定（源自 hr 系列 bat，已是本项目采集惯例）：每轮采集产出
# extract.log — 采集清单（版本/时间/路径/步骤序） manifest()
# info.log — 每步动作成功摘要 info()
# error.log — 每步动作失败详情 error()
#
# 行格式与 stderr log_impl 一致：util.time_format("2006/01/02 15:04:05") + " [level] msg"，
# 便于分析师跨控制台/文件逐行对照。纯文件写入，不镜像 stderr（职责分离）。
#
# 用法：
# load("@std:logfile", "logfile")
# lf = logfile.open(work_dir + "\\workLogs") # 自动建目录
# lf.manifest("VERSION 1.0.1") # → extract.log
# lf.info("fs.copy done") # → info.log
# lf.error("reg.export failed: ...") # → error.log

load("@std:file", "file")
load("@std:fs", "fs")
load("@std:path", "path")
load("@std:util", "util")

def _open(dir):
    fs.mkdir(dir)
    def _append(name, level, msg):
        line = util.time_format("2006/01/02 15:04:05") + " [" + level + "] " + msg
        file.write_text(path = path.join(dir, name), content = line + "\n", append = True).unwrap()
    def _info(msg):
        _append("info.log", "info", msg)
    def _error(msg):
        _append("error.log", "error", msg)
    def _manifest(msg):
        _append("extract.log", "manifest", msg)
    return struct(
        info     = _info,
        error    = _error,
        manifest = _manifest,
    )

logfile = struct(open = _open)
