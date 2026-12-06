# ExampleAV product template (synthetic vendor; no real endpoint data).
#
# Detailed usage (per-file contracts / fragment snippets / fixtures):
#   template/README.md
#
# Fixed exports:
#   CFG     - session config, single source for both the entry and run_plan
#   product - def product(ctx) -> list[descriptor]
#   WRITES  - write-set declaration used by run_plan collision checks
#
# Replace the ExampleAV placeholders, then add collection fragments inside
# product(ctx). The default product collects only generic system evidence so
# the template runs on a clean machine without the vendor product installed.
load("//lib/system.star", "system")

CFG = {
    "name": "ExampleAV",
    "pack": "ExampleAV",
    # Synthetic install path: the template must not probe a real product.
    # For a real product prefer "reg_base": "HKLM\\SOFTWARE\\<vendor>\\<product>"
    # (ctx.prog() then resolves the installpath value).
    "install_path": "C:\\Program Files\\ExampleAV\\EndpointAgent",
    "admin": False,
}

# Only consumed by run_plan (multi-plan write-set collision precheck); run()
# ignores this list. Directory prefixes end with "/", root files use the exact
# name, and "singleton" means the session executes that leaf once at the sink.
WRITES = [
    {"dir": "ExampleAV/", "mode": "exclusive"},
    {"dir": "system/", "mode": "singleton"},
    # Uncomment together with event_logs(ctx, ...):
    # {"dir": "EventLogs/", "mode": "singleton"},
]

def product(ctx):
    # Generic system evidence is safe on any Windows host. Add vendor-specific
    # fragments here and concatenate their descriptor lists:
    #
    #   load("//lib/registry/reg_export.star", "reg_export")
    #   load("//lib/file/file_tree.star", "file_tree")
    #   load("//lib/event/event_logs.star", "event_logs")
    #
    #   sources = system(ctx)
    #   sources += reg_export(ctx, key = "HKLM\\SOFTWARE\\ExampleAV\\EndpointAgent",
    #                         label = "ExampleAV install")
    #   sources += file_tree(ctx)                    # scans ctx.prog(), writes pack/fileTree.log
    #   sources += event_logs(ctx, logs = ["System", "Application"], days = 7)
    #   return sources
    #
    # Every fragment returns a list of report descriptors (module/output/label).
    # Product-specific constants (process names, copy lists, install-path
    # candidates) stay in this action directory or the product's lib/ folder.
    return system(ctx)
