# starlark/lib/contract.star
# 函数式契约校验。规则 = 纯函数 config -> Result，零副作用，
# 同输入同输出。组合子：required / choice / xor / at_least_one / when（条件包裹）/
# all（合取折叠，首遇 Err 短路）；check = 折叠 + errors.fail。
#
# 依赖方向：contract.star ← errors.star（make/fail）+ err.star（Ok/Err）；无环。
#
# 语义注记：
# required(name)：缺 key / 空串 → CONFIG_MISSING_KEY(key)；空 list/dict →
# CONFIG_EMPTY。只查“存在且非空”，类型由调用方按需另加校验。
# choice(name, choices)：键缺省（None）→ Ok 跳过（可选枚举语义，kind 缺省 installed
# 即靠此通过）；值不在 choices → CONFIG_BAD_CHOICE(key/value/choices)。
# xor(a, b)：a 与 b 皆真（非空）→ CONFIG_XOR(keys)。
# at_least_one(a, b)：a 与 b 皆空 → CONFIG_MISSING_IF(keys)（run.star installed 产品
# install_path|reg_base 二选一）。
# when(pred, rule)：pred(config) 真 → rule(config)；否则 Ok(config)（条件包裹）。
# all(*rules)：左折叠，首遇 Err 返回短路（后续规则不执行）。
# check(config, rules)：res = all(*rules)(config)；非 ok → errors.fail(res.code,
# **res.params)（作者入口，结构化冒泡）；合法 → 返回 config。
#
# 用法：
# load("@std:contract", "contract")
# contract.check(config, [
# contract.required("name"),
# contract.choice("kind", ["installed", "system"]),
# contract.when(lambda c: c.get("kind", "installed") == "installed",
# contract.required("pack")),
# contract.xor("install_path", "reg_base"),
# contract.when(lambda c: c.get("kind", "installed") == "installed",
# contract.at_least_one("install_path", "reg_base")),
# ])

load("@std:errors", "errors")
load("@std:err", "Ok", "Err")

def required(name):
    def rule(config):
        v = config.get(name)
        if v == None:
            return Err(errors.make("CONFIG_MISSING_KEY", key = name))
        if type(v) == "string" and v == "":
            return Err(errors.make("CONFIG_MISSING_KEY", key = name))
        if type(v) in ("list", "dict") and len(v) == 0:
            return Err(errors.make("CONFIG_EMPTY", key = name))
        return Ok(config)
    return rule                                   # 柯里化

def choice(name, choices):
    def rule(config):
        v = config.get(name)
        if v == None:
            return Ok(config)                     # 键缺省（可选枚举）：跳过校验
        if v not in choices:
            return Err(errors.make("CONFIG_BAD_CHOICE", key = name, value = v, choices = choices))
        return Ok(config)
    return rule

def when(pred, rule):                             # 高阶：条件包裹
    def composed(config):
        return rule(config) if pred(config) else Ok(config)
    return composed

def xor(a, b):
    def rule(config):
        if config.get(a) and config.get(b):
            return Err(errors.make("CONFIG_XOR", keys = [a, b]))
        return Ok(config)
    return rule

def at_least_one(a, b):
    def rule(config):
        if not config.get(a) and not config.get(b):
            return Err(errors.make("CONFIG_MISSING_IF", keys = [a, b]))
        return Ok(config)
    return rule

def all(*rules):                                  # 折叠：首遇 Err 短路
    def composed(config):
        for r in rules:
            res = r(config)
            if not res.ok:
                return res
        return Ok(config)
    return composed

def check(config, rules):
    res = all(*rules)(config)
    if not res.ok:
        errors.fail(res.code, **res.params)       # FAIL[CONFIG_MISSING_KEY] key=name
    return config

contract = struct(
    required     = required,
    choice       = choice,
    when         = when,
    xor          = xor,
    at_least_one = at_least_one,
    all          = all,
    check        = check,
)
