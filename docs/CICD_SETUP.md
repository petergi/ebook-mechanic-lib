# Maintaining the workflows

Consult [current workflow coverage](CI.md) before changing branch protection
or choosing required job names. The default branch has a dedicated workflow.
The main and develop workflow has different jobs and a separate coverage rule.

When a workflow changes, verify the target branches, runner and Go versions,
module checks, fixture generation and failure propagation against its YAML.
Review artifact names together with the workflow that consumes them. Benchmark
comments depend on the workflow name and permissions. A successful local run
does not test hosted caching, permission grants, uploads or comments.

Use [local checks](TESTING.md) in an isolated checkout before relying on
hosted results. Treat changes to repository settings, hooks and wiki content
as separate operations.
