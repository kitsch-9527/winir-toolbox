# starlark/lib/encoding.star
# 文本编码标准库模块（分名：bytes→str 的解码唯一普通话）。
#
# encode / decode 把"字节"与"文本"显式分野（Starlark str 域约定 UTF-8）：
# decode(bytes, encoding="auto") -> str 原始字节 → UTF-8 文本（auto GBK 兜底）
# encode(str, encoding="utf8") -> bytes UTF-8 文本 → 指定编码字节
#
# 与 file.read_text（文件 + 解码合一快捷）区别：decode 是内存字节 → 文本的独立原语，
# 命令输出、旧 legacy 文件、网络抓包均可显式解码。command.text 即
# encode 域外的星层组合（run 保真字节 + decode 显式取文本），见 @std:command。
#
# 值单源 internal/common/textenc（读/写/命令同表）；auto GBK 兜底时经引擎
# thread.Print 打 encoding_fallback 警告（与 file_read_text 同方言，可审计）。
#
# 补乱码根因（command_run 曾把 GBK 字节塞进 str 域 → file.write_text 静默替换
# U+FFFD）：证据落盘用 command.run → file.write_bytes（原样字节）；取文本走 decode。
#
# 用法：
# load("@std:encoding", enc = "encoding") # 别名防遮蔽（模块变量名 encoding）
# txt = enc.decode(b"...", encoding = "auto").unwrap() # bytes → str
# raw = enc.encode(txt, encoding = "gbk").unwrap() # str → bytes
#
# 注意：目标变量不可命名 encoding —— @std:command 的 command.text lambda 形参
# 就叫 encoding，会遮蔽本模块变量；用别名（如 enc）按需规避。

load("@std:err", "err")

encoding = struct(
    decode = err.wrap(encoding_decode),
    encode = err.wrap(encoding_encode),
)
