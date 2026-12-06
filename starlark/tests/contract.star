# starlark/tests/contract.star —— 函数式契约校验规则 selftest（step2，
# 覆盖：required / choice / xor / when / at_least_one / all（短路）/ check（折叠 + errors.fail）。
# 规则 = 纯函数 config -> Result（ok/code/kind/params）；check = 折叠 + errors.fail。
# 运行：toolbox-engage collect starlark/tests/contract.star
load("@std:log", "log")
load("@std:contract", "contract")
load("@std:err", "Ok")

# ── required：缺 name / 空串 → CONFIG_MISSING_KEY(key)；有值 → Ok ──
r = contract.required("name")({})
log.assert((not r.ok) and r.code == "CONFIG_MISSING_KEY" and r.kind == "usage" and r.params["key"] == "name",
    {"zh": "required 缺 name→CONFIG_MISSING_KEY(key=name)", "en": "required missing name -> CONFIG_MISSING_KEY(key)"})

r0 = contract.required("name")({"name": ""})
log.assert((not r0.ok) and r0.code == "CONFIG_MISSING_KEY",
    {"zh": "required 空串→CONFIG_MISSING_KEY", "en": "required empty string -> CONFIG_MISSING_KEY"})

r1 = contract.required("name")({"name": "x"})
log.assert(r1.ok and r1.val == {"name": "x"},
    {"zh": "required 有值→Ok 原 config", "en": "required present -> Ok(config)"})

# ── required：空 list/dict → CONFIG_EMPTY ──
r2 = contract.required("items")({"items": []})
log.assert((not r2.ok) and r2.code == "CONFIG_EMPTY",
    {"zh": "required 空 list→CONFIG_EMPTY", "en": "required empty list -> CONFIG_EMPTY"})

r3 = contract.required("config")({"config": {}})
log.assert((not r3.ok) and r3.code == "CONFIG_EMPTY",
    {"zh": "required 空 dict→CONFIG_EMPTY", "en": "required empty dict -> CONFIG_EMPTY"})

# ── choice：坏值 → CONFIG_BAD_CHOICE(key/value/choices)；合法值/缺省 → Ok ──
rc = contract.choice("kind", ["installed", "system"])({"kind": "weird"})
log.assert((not rc.ok) and rc.code == "CONFIG_BAD_CHOICE" and rc.kind == "usage" and
           rc.params["key"] == "kind" and rc.params["value"] == "weird" and
           rc.params["choices"] == ["installed", "system"],
    {"zh": "choice 坏值→CONFIG_BAD_CHOICE(key/value/choices)", "en": "choice bad value -> CONFIG_BAD_CHOICE"})

rc2 = contract.choice("kind", ["installed", "system"])({"kind": "system"})
log.assert(rc2.ok, {"zh": "choice 合法值→Ok", "en": "choice valid -> Ok"})

rc3 = contract.choice("kind", ["installed", "system"])({})
log.assert(rc3.ok, {"zh": "choice 缺省键→Ok（kind 缺省 installed 语义）", "en": "choice absent key -> Ok (default semantics)"})

# ── xor：双路径并存 → CONFIG_XOR(keys)；单路径 → Ok ──
rx = contract.xor("install_path", "reg_base")({"install_path": "a", "reg_base": "b"})
log.assert((not rx.ok) and rx.code == "CONFIG_XOR" and rx.kind == "usage" and
           rx.params["keys"] == ["install_path", "reg_base"],
    {"zh": "xor 双路径→CONFIG_XOR(keys)", "en": "xor both -> CONFIG_XOR(keys)"})

rx2 = contract.xor("install_path", "reg_base")({"install_path": "a"})
log.assert(rx2.ok, {"zh": "xor 单路径→Ok", "en": "xor single -> Ok"})

# ── when：pred=false → Ok（不应用规则）；pred=true + 规则败 → Err ──
rw = contract.when(lambda c: c.get("admin", True), contract.required("name"))({"admin": False})
log.assert(rw.ok, {"zh": "when pred=false→Ok（不应用规则）", "en": "when pred false -> Ok"})

rw2 = contract.when(lambda c: c.get("admin", True), contract.required("name"))({"admin": True})
log.assert((not rw2.ok) and rw2.code == "CONFIG_MISSING_KEY",
    {"zh": "when pred=true + 规则败→Err", "en": "when pred true + rule fails -> Err"})

# ── at_least_one：两者皆空 → CONFIG_MISSING_IF(keys)；其一非空 → Ok ──
ra = contract.at_least_one("install_path", "reg_base")({})
log.assert((not ra.ok) and ra.code == "CONFIG_MISSING_IF" and ra.kind == "usage" and
           ra.params["keys"] == ["install_path", "reg_base"],
    {"zh": "at_least_one 双空→CONFIG_MISSING_IF(keys)", "en": "at_least_one both empty -> CONFIG_MISSING_IF"})

ra2 = contract.at_least_one("install_path", "reg_base")({"install_path": "a"})
log.assert(ra2.ok, {"zh": "at_least_one 其一非空→Ok", "en": "at_least_one present -> Ok"})

# ── all：首遇 Err 短路（后续规则不执行——用计数器证明）──
_calls = [0]
def _track(config):
    _calls[0] += 1
    return Ok(config)

ra3 = contract.all(contract.required("name"), _track)({})
log.assert((not ra3.ok) and ra3.code == "CONFIG_MISSING_KEY" and _calls[0] == 0,
    {"zh": "all 首遇 Err 短路（后续规则不执行）", "en": "all short-circuits on first Err"})

ra4 = contract.all(contract.required("name"), contract.required("pack"))({"name": "x", "pack": "p"})
log.assert(ra4.ok and ra4.val["pack"] == "p",
    {"zh": "all 全过→Ok 原 config", "en": "all pass -> Ok(config)"})

# ── check：合法 config 返原 config；非法 → errors.fail（attempt 捕获 dict code/kind）──
cfg = {"name": "x", "kind": "installed", "pack": "p", "install_path": "a"}
ret = contract.check(cfg, [contract.required("name"), contract.choice("kind", ["installed", "system"])])
log.assert(ret == cfg, {"zh": "check 合法 config→返回原 config", "en": "check valid -> returns config"})

okc, ec = attempt(lambda: contract.check({"kind": "installed", "pack": "p"},
                                         [contract.required("name")]))
log.assert((not okc) and ec["code"] == "CONFIG_MISSING_KEY" and ec["kind"] == "usage" and
           ec["params"] == {"key": "name"},
    {"zh": "check 非法→errors.fail 结构化 code/kind", "en": "check invalid -> errors.fail structured"})

log.write("info", {"zh": "contract selftest 通过（required/choice/xor/when/at_least_one/all/check）",
                   "en": "contract selftest passed (required/choice/xor/when/at_least_one/all/check)"})

loaded_contract = True  # run_all 聚合导入锚点（官方库 ）
