# starlark/lib/command.star
# Command execution module
#
# 去透传层：command_run 原语经 err.wrap 声明为 Result 模块（契约单点 @std:err）。
# args 默认由 builtin 处理。调用点四选一（unwrap/expect/unwrap_or/inspect_err）。
#
# 分名契约（G3，乱码根治）：
# run(cmd, args?, timeout?) -> Bytes 原始输出字节，零字符集处理
# （zh 系统 systeminfo 等为 GBK/OEM）；timeout 秒（0/缺省 = 不限制），
# 超时按进程树终止并返回错误。
# text(cmd, args?, encoding="auto") -> String run + auto 解码 → UTF-8 文本
#
# run 保真：证据落盘用 command.run(...) → file.write_bytes（原样字节，查看端 auto 读）。
# text 是纯星层组合（Go 侧无 command_text builtin），但 _text 内部**只能调裸内部
# builtin**（command_run / encoding_decode），不能调 err.wrap 后的模块方法——否则
# 触发 go-starlark 递归误报（err.star _wrap 的 `lambda **kw` 全部共用同一 funcode，
# 嵌套两个包裹 lambda 同栈即判「called recursively」；实测 encoding.star 已踩）。
# 外层由 err.wrap(_text) 包一次：exec 失败 / 未知编码均随之降级为 Result。
#
# Usage:
# load("@std:command", "command")
# raw = command.run(cmd = "whoami").unwrap() # bytes
# txt = command.text(cmd = "whoami").unwrap() # str（UTF-8）

load("@std:err", "err")

def _text(cmd, args = None, encoding = "auto"):
 # args=None 不可显式传入（command_run 的 args? 收 *starlark.List，显式 None 会
 # 被 UnpackArgs 判 got NoneType, want list），缺省时不带该参数。
    if args == None:
        raw = command_run(cmd = cmd)
    else:
        raw = command_run(cmd = cmd, args = args)
    return encoding_decode(data = raw, encoding = encoding)

command = struct(
    run  = err.wrap(command_run),
    text = err.wrap(_text),
)
