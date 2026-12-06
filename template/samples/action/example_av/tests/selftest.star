# Runtime selftest for the ExampleAV template.
#
# Runs the real product against the host and asserts the session directory was
# created. It writes under build/ so it never mixes with evidence runs.
#
# Usage: stage this directory under samples/action/example_av (so the
# //action/example_av load label resolves against samples/.collectroot), then:
#   build\toolbox-engage.exe collect samples\action\example_av\tests\selftest.star --lang zh
# Main-repo equivalent: go test .\internal\engine -run TestTemplateSelftest -count=1
# Details: template/README.md
load("@lib:run", "run")
load("@std:log", "log")
load("//action/example_av/product.star", "product", "CFG")

def main():
    cfg = dict(CFG)
    cfg["name"] = "example_av_selftest"
    cfg["base"] = "build"
    cfg["remove_dir"] = False

    sess = run(cfg, product)
    log.assert(len(sess) > 0,
               {"zh": "example_av selftest 应返回会话目录",
                "en": "example_av selftest should return a session directory"})
    log.write("info", {"zh": "example_av selftest 通过: " + sess,
                       "en": "example_av selftest passed: " + sess})

main()
