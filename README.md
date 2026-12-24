# GoForj Compose deployment smoke test

This temporary fixture tests [GoForj PR 453](https://github.com/goforj/goforj/pull/453). A push to main builds the generated API. A successful build triggers the generated deployment script on a new standard GitHub-hosted Ubuntu runner.

The deployment job builds the CLI from the PR commit, uses SSH to reach Docker on the same disposable runner and checks both readiness and the API response. The workflow uses a synthetic environment and a loopback SSH connection. It has no access to a production host.
