# samples/lib/process/ptree.star —— 原子片段：进程树文本（系统快照）
# 契约：fragment(ctx, ...params) -> list[描述符 dict]。
# 从进程清单（ps.list 行）按 ppid 组装树文本（system_scan「包含进程树」对位）：
# [pid] name (ppid=NNN)
# 缩进两级表父子。孤儿（父不在清单）挂顶层；孤儿环由 visited 守卫终止。
# 方言约束：引擎禁递归 + 禁 while —— DFS 用显式栈迭代（经典递归→迭代正解），
# 迭代上界 2N+1（根 ≤N + 子压栈 ≤N，每次迭代恰弹一元素）。
load("@lib:collect", "collect_t")
load("@std:path", "path")
load("@std:ps", "ps")
load("@std:out", "out")
load("@std:file", "file")

# 采集点表（collect-table-design v1.0）
PROC_TREE = {"module": "process-tree", "render": "tree-view"}

# 写入面声明（会话写入面契约）：根层文件名单源（原 output_name 参数全仓无覆写，删逃生口——
# 根层文件按 用确切文件名声明，参数化会击穿声明真实性）
WRITES = [{"dir": "process_tree.txt", "mode": "exclusive"}]

def ptree(ctx):
    workdir = ctx.workdir()
    data_path = path.join(workdir, "process_tree.txt")

    def _action():
        procs = ps.list().unwrap_or([])
        lines = render_tree(procs)
 # 裸文本走 file.write_text（out.text 是 dict 行渲染器，list[str] 会被静默跳过）
        file.write_text(path = data_path, content = "\n".join(lines) + "\n").unwrap()
        return lines
    return collect_t(PROC_TREE, workdir, data_path, "进程树", _action,
                     logger = ctx.log(),
                     name = "组装进程树")

# render_tree(procs) -> list[str]：纯函数（tests 直测）。
# 子序按 pid 升序（稳定）；DFS 前序 = 树文本阅读序。
def render_tree(procs):
    by_pid = {}
    children = {}
    for p in procs:
        pid = p.get("pid", 0)
        by_pid[pid] = p
        ppid = p.get("ppid", 0)
        if ppid not in children:
            children[ppid] = []
        children[ppid].append(pid)
 # starlark 迭代 dict 期间禁止写入（含赋值）——排序结果装新 dict
    sorted_children = {}
    for k in children:
        sorted_children[k] = sorted(children[k])

    lines = []
    visited = {}

 # 栈初始化：根（父不在清单）逆序压栈 → pop 顺序 = 清单序
    stack = []
    for i in range(len(procs) - 1, -1, -1):
        pid = procs[i].get("pid", 0)
        if procs[i].get("ppid", 0) not in by_pid:
            stack.append((pid, 0))

 # DFS 前序（显式栈）；visited 守卫使孤儿环自然终止
    for _ in range(2 * len(procs) + 1):
        if len(stack) == 0:
            break
        item = stack.pop()
        pid = item[0]
        depth = item[1]
        if pid in visited or pid not in by_pid:
            continue
        visited[pid] = True
        indent = ""
        for _ in range(depth):
            indent = indent + "  "
        p = by_pid[pid]
        lines.append(indent + "[" + str(pid) + "] " + p.get("name", "") +
                     " (ppid=" + str(p.get("ppid", 0)) + ")")
        kids = sorted_children.get(pid, [])
        for i in range(len(kids) - 1, -1, -1):
            stack.append((kids[i], depth + 1))

 # 兜底：超界截断不应发生——发生即平铺余量，不丢进程
    for p in procs:
        pid = p.get("pid", 0)
        if pid not in visited:
            lines.append("[" + str(pid) + "] " + p.get("name", "") +
                         " (ppid=" + str(p.get("ppid", 0)) + ")")
    return lines
