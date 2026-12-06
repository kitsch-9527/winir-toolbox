# starlark/lib/fs.star
# Filesystem operations module
#
# 去透传层：filesystem_list/tree/find 经 err.wrap 声明为 Result 模块（契约单点
# @std:err），调用点四选一（unwrap/expect/unwrap_or/inspect_err）。move/remove
# 为动作 builtin（fs_move/fs_remove），不迁移仍抛错。
# io+copy 重设计：fs.copy / fs.copy_filtered 退役（调用点已迁 @lib:copy）——
# copy 三环编排在 @lib:copy；本模块保留 copy 原语（7）（copy_fileex/walk_filtered/vss_*/
# disk_free）供 @lib:copy 消费（@lib 受限 predeclared 只能经 @std）。
#
# 注：star 方言禁递归与 while，递归遍历由 fs.find（Go filepath.Walk）承接。
#
# Usage:
# load("@std:fs", "fs")
# files = fs.list(path = "C:\\").unwrap_or([])

load("@std:err", "err")

fs = struct(
    list   = err.wrap(filesystem_list),
    tree   = err.wrap(filesystem_tree),
    find   = err.wrap(filesystem_find),
    move   = fs_move,
    remove = fs_remove,
    mkdir  = mkdir_all,   # io-shrink：mkdir fold 进 fs（io 模块已随 io-shrink 删除）
 # io+copy 重设计：copy 原语（7）——Go 只留无状态原语，三环编排
 # 在 @lib:copy。非 err.wrap（copy_fileex 三态 dict 不抛 / vss/walk/disk 失败抛
 # 结构化错误，@lib:copy 用 attempt 判别）。@lib 受限 predeclared 只能经 @std 消费。
    copy_fileex   = copy_fileex,
    walk_filtered = walk_filtered,
    vss_create    = vss_create,
    vss_delete    = vss_delete,
    vss_map       = vss_map,
    vss_list      = vss_list,
    disk_free     = disk_free,
)
