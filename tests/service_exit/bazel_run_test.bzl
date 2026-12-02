"""A test that runs a service or service group the way `bazel run` does."""

load("@bazel_lib//lib:paths.bzl", "to_rlocation_path")

def _bazel_run_test_impl(ctx):
    executable = ctx.actions.declare_file(ctx.label.name + ".exe")
    ctx.actions.symlink(
        output = executable,
        target_file = ctx.executable._driver,
        is_executable = True,
    )

    runfiles = ctx.runfiles(files = [ctx.executable.target]).merge_all([
        ctx.attr.target[DefaultInfo].default_runfiles,
        ctx.attr._driver[DefaultInfo].default_runfiles,
    ])
    environment = ctx.attr.target[RunEnvironmentInfo].environment | {
        "EXPECTED_EXIT_CODE": str(ctx.attr.exit_code),
        "EXPECTED_OUTPUT": ctx.attr.expected_output,
        "INTERRUPT_ON": ctx.attr.interrupt_on,
        "TARGET_TO_RUN": to_rlocation_path(ctx, ctx.executable.target),
    }
    if ctx.attr.keep_services_up:
        environment["SVCINIT_KEEP_SERVICES_UP"] = "True"
    return [
        DefaultInfo(executable = executable, runfiles = runfiles),
        RunEnvironmentInfo(environment = environment),
    ]

bazel_run_test = rule(
    implementation = _bazel_run_test_impl,
    attrs = {
        "exit_code": attr.int(
            doc = "The exit code svcinit is expected to exit with.",
        ),
        "expected_output": attr.string(
            doc = "If set, svcinit's output is expected to contain this text once svcinit has exited.",
        ),
        "interrupt_on": attr.string(
            doc = "If set, svcinit is interrupted a moment after it outputs this text.",
        ),
        "keep_services_up": attr.bool(
            doc = "Runs the target as if the `keep_services_up` flag was set.",
        ),
        "target": attr.label(
            mandatory = True,
            executable = True,
            cfg = "target",
            providers = [RunEnvironmentInfo],
        ),
        "_driver": attr.label(default = ":bazel_run", executable = True, cfg = "target"),
    },
    test = True,
)
