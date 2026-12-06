# starlark/tests/encoding.star —— @std:encoding / @std:command selftest
# 覆盖：G3 分名契约（command.run → bytes 保真 / decoding bytes↔str）、
# auto 检测（UTF-8 / GBK 兜底）、显式 gbk/utf8、encode 对称往返。
# 运行：go test ./internal/engine/ -run TestStdlibSelfTest && toolbox-engage collect starlark/tests/encoding.star
load("@std:log", "log")
load("@std:encoding", enc = "encoding")
load("@std:command", "command")

# ── decode：auto / 显式（err.wrap 包装是 kwargs-only，全用命名参数）────────

log.assert(enc.decode(data = b"hello").unwrap() == "hello",
    {"zh": "auto ASCII 原样透传", "en": "auto passes ASCII through"})

log.assert(enc.decode(data = b"\xd6\xd0\xce\xc4").unwrap() == "中文",
    {"zh": "auto 无 BOM GBK 兜底（中文）", "en": "auto GBK fallback (中文)"})

log.assert(enc.decode(data = b"\xe4\xb8\xad\xe6\x96\x87").unwrap() == "中文",
    {"zh": "auto 合法 UTF-8 识别", "en": "auto recognizes valid UTF-8"})

log.assert(enc.decode(data = b"\xd6\xd0", encoding = "gbk").unwrap() == "中",
    {"zh": "显式 gbk 解码", "en": "explicit gbk decode"})

log.assert(enc.decode(data = b"\xe4\xb8\xad", encoding = "utf8").unwrap() == "中",
    {"zh": "显式 utf8 解码", "en": "explicit utf8 decode"})

# ── encode：对称往返 ─────────────────────────────────────────

log.assert(enc.encode(text = "中文", encoding = "gbk").unwrap() == b"\xd6\xd0\xce\xc4",
    {"zh": "enc = gbk 字节（GBK= D6 D0 CE C4）", "en": "encode gbk bytes"})

log.assert(enc.encode(text = "中文").unwrap() == b"\xe4\xb8\xad\xe6\x96\x87",
    {"zh": "enc 缺省 utf8 字节", "en": "encode defaults to utf8"})

log.assert(enc.decode(data = enc.encode(text = "中文").unwrap()).unwrap() == "中文",
    {"zh": "encode→decode 往返一致", "en": "encode→decode roundtrip"})

# ── command 分名契约（乱码根治的落点）────────────────────────

raw = command.run(cmd = "echo hi").unwrap()
log.assert(type(raw) == "bytes",
    {"zh": "command.run 返回 bytes 而非 string（G3 保真）", "en": "command.run returns bytes (fidelity)"})

txt = command.text(cmd = "echo hi").unwrap()
log.assert(type(txt) == "string" and "hi" in txt,
    {"zh": "command.text 星层组合返回 UTF-8 文本", "en": "command.text returns UTF-8 text"})

# 中文文本经 command.text 显式解码：zh cmd 输出 GBK，auto→GBK 兜底；UTF-8 环境 auto→utf8。
hw = command.text(cmd = "echo 中文").unwrap()
log.assert("中文" in hw,
    {"zh": "command.text 中文不乱码（auto 双向都能解）", "en": "command.text Chinese intact (auto)"})

log.write("info", {"zh": "encoding/command selftest 通过（GBK 保真 + 显式解码 + roundtrip）",
                   "en": "encoding/command selftest passed (GBK fidelity + explicit decode + roundtrip)"})

loaded_encoding = True  # run_all 聚合导入锚点（官方库 ）
