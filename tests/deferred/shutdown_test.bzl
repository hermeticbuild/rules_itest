def _shell_quote(value):
    return "'" + value.replace("'", "'\"'\"'") + "'"

def _deferred_shutdown_test_impl(ctx):
    test_env = ctx.attr.test[RunEnvironmentInfo].environment
    test_path = ctx.executable.test.short_path

    env_lines = [
        "export {}={}".format(key, _shell_quote(value))
        for key, value in sorted(test_env.items())
    ]

    script = ctx.actions.declare_file(ctx.label.name + ".sh")
    ctx.actions.write(
        output = script,
        is_executable = True,
        content = """#!/usr/bin/env bash
set -euo pipefail

log_file="${{TEST_TMPDIR}}/deferred_shutdown.log"
test_path="${{TEST_SRCDIR}}/${{TEST_WORKSPACE}}/{test_path}"

{env}

set +e
"${{test_path}}" >"${{log_file}}" 2>&1
status=$?
set -e

cat "${{log_file}}"

if [[ "${{status}}" -ne 0 ]]; then
    echo "expected the test that starts the deferred service to pass" >&2
    exit 1
fi

# deferred_service.go logs this once it receives its shutdown signal.
if ! grep -F {service_output_prefix} "${{log_file}}" | grep -F "Shutting down..." >/dev/null; then
    echo "expected the started deferred service to receive its shutdown signal before svcinit exited" >&2
    exit 1
fi
""".format(
            env = "\n".join(env_lines),
            service_output_prefix = _shell_quote(str(ctx.attr.service.label) + "> "),
            test_path = test_path,
        ),
    )

    runfiles = ctx.runfiles(files = [ctx.executable.test])
    runfiles = runfiles.merge(ctx.attr.test.default_runfiles)

    return [
        DefaultInfo(
            executable = script,
            runfiles = runfiles,
        ),
    ]

deferred_shutdown_test = rule(
    implementation = _deferred_shutdown_test_impl,
    attrs = {
        "service": attr.label(
            mandatory = True,
            doc = "The deferred service that the test starts through the control API.",
        ),
        "test": attr.label(
            mandatory = True,
            executable = True,
            cfg = "target",
            providers = [RunEnvironmentInfo],
        ),
    },
    test = True,
)
