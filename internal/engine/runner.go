package engine

import (
	"fmt"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// Runner is the single public entry-execution seam. The caller owns the
// StarlarkEnv; Runner only resolves and executes a high-level request.
type Runner interface {
	Run(env *StarlarkEnv, req RunRequest) (RunResult, error)
}

// Executor is an internal execution seam for a resolved plan.
type Executor interface {
	Execute(env *StarlarkEnv, plan RunPlan) (RunResult, error)
}

type ExecutorFunc func(env *StarlarkEnv, plan RunPlan) (RunResult, error)

type defaultRunner struct {
	executor Executor
}

type defaultExecutor struct{}

func flattenArgv(argv [][]string) []string {
	if len(argv) == 0 {
		return nil
	}
	return append([]string(nil), argv[0]...)
}

// NewRunner returns the default, stateless entry-execution facade.
func NewRunner() Runner {
	return newRunner(defaultExecutor{})
}

func newRunner(executor Executor) Runner {
	return defaultRunner{executor: executor}
}

func (r defaultRunner) Run(env *StarlarkEnv, req RunRequest) (RunResult, error) {
	plan, err := PlanRun(req)
	if err != nil {
		return RunResult{}, err
	}
	return r.executor.Execute(env, plan)
}

func (f ExecutorFunc) Execute(env *StarlarkEnv, plan RunPlan) (RunResult, error) {
	return f(env, plan)
}

func (defaultExecutor) Execute(env *StarlarkEnv, plan RunPlan) (RunResult, error) {
	// 能力角色守卫：SetRun 下跑 engage 的 .tbp → 入口前给可操作错误（先于惰性缺 builtin）。
	if blocked, err := guardEngageRoleUnderRun(env, plan); blocked {
		return RunResult{}, err
	}

	stdlib, err := materializeRunSource(env, plan.StdlibSource, starlarkrt.StdlibRepo)
	if err != nil {
		return RunResult{}, err
	}
	official, err := materializeRunSource(env, plan.OfficialSource, starlarkrt.OfficialRepo)
	if err != nil {
		return RunResult{}, err
	}
	project, err := materializeRunSource(env, plan.ProjectSource, "")
	if err != nil {
		return RunResult{}, err
	}

	return executeResolvedPlan(env, plan, stdlib, official, project)
}

func materializeRunSource(env *StarlarkEnv, source RunSource, repo string) (RepoProvider, error) {
	switch source.Kind {
	case RunSourceEnvStdlib:
		return NewDiskProvider(env.libRoot), nil
	case RunSourceDisk:
		return NewDiskProvider(source.Root), nil
	case RunSourceBundle:
		return NewBundleProvider(repo, source.Files), nil
	default:
		return nil, fmt.Errorf("unsupported run source %d", source.Kind)
	}
}

func executeResolvedPlan(env *StarlarkEnv, plan RunPlan, stdlib, official, project RepoProvider) (RunResult, error) {
	prevFile := env.testFileLabel
	prevRoot := env.testProjectRoot
	if plan.TestContext != nil {
		env.testFileLabel = plan.TestContext.File
		env.testProjectRoot = plan.TestContext.Root
	}
	defer func() {
		env.testFileLabel = prevFile
		env.testProjectRoot = prevRoot
	}()

	if err := env.runEntry(stdlib, official, project, plan.CanonicalEntry, plan.Argv); err != nil {
		return RunResult{}, err
	}
	return RunResult{Globals: env.Globals()}, nil
}
