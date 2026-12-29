# Changelog

## Unreleased

- fix: release binaries are no longer built with coverage instrumentation; it was meant for e2e test builds only
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.9.5

### Dependency updates

- github.com/DataDog/datadog-api-client-go/v2 v2.68.0 → v2.69.0
- github.com/cenkalti/backoff/v5 v5.0.3 (removed)
- github.com/klauspost/compress v1.20.5 → v1.21.0
- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19
- github.com/steadybit/extension-kit v1.13.4 → v1.13.6
- go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.72.0 → v0.73.0
- go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.47.0 → v1.48.0
- go.opentelemetry.io/proto/otlp v1.11.1 → v1.12.0
- golang.org/x/sys v0.50.0 → v0.51.0
- google.golang.org/genproto/* v0.0.0-20261202194610-22e8acf14972 → v0.0.0-20261208174415-ec42e8b014cb (2 modules)

## v1.9.4

### Dependency updates

- github.com/DataDog/datadog-api-client-go/v2 v2.67.0 → v2.68.0
- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.9.3

- fix: the Steadybit logo in downtime messages is loaded from hub.steadybit.com instead of downloads.steadybit.com
- fix: texts quote values and labels with double quotes instead of single quotes. This also changes the titles of the events sent to Datadog: update Datadog filters or alerts that match the old single-quoted titles
- fix: the check mode parameter is called "Check mode", like in the other checks, and its description asks whether the expected status is observed at least once or all the time
- fix: wording of the monitor status check description
- fix: sentence case for all user-visible labels and the events sent to Datadog, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- alpine 3.24 → 3.25
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v1.9.2

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: cap the response body in monitor discovery errors
- chore: fail the monitor discovery when any page fails
- chore: fail the monitor discovery when no page can be retrieved
- chore: stop passing the unused token to ghcr-cleanup (#262)
- fix: monitor discovery reports an error when a page can't be read, instead of an incomplete list
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.9.1

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump the steadybit group with 2 updates
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#255)
- ci: restart test environments without the deployer token (#258)
- ci: stop passing unused secrets to the shared workflow (#257)

## v1.9.0

- build(deps): bump the steadybit group with 2 updates
- chore(deps): bump golang.org/x/net to v0.62.0
- feat: The monitor status check shows Fail early with the other check settings and its Multi Alert Filter in a "Multi Alert" group
- feat: show Fail early with the other check settings
- feat: show the Multi Alert Filter in a Multi Alert group
- fix(chart): raise default memory to 32Mi request / 64Mi limit (#253)
- fix(chart): raise default memory to 32Mi request / 64Mi limit (was 16Mi / 32Mi), to leave room for large monitor lists

## v1.8.37

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/extension-kit

## v1.8.36

- build(deps): bump github.com/DataDog/datadog-api-client-go/v2
- build(docker): build with golang:1.27-alpine to pick up Go patch releases

## v1.8.35

- build(deps): bump goreleaser/goreleaser from v2.18.2 to v2.18.3

## v1.8.34

- chore(deps): bump golang.org/x/net to v0.61.0
- chore(deps): update go toolchain to 1.27.2

## v1.8.33

- build(deps): bump github.com/DataDog/datadog-api-client-go/v2
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.8.32

- build(deps): bump goreleaser/goreleaser from v2.18.1 to v2.18.2

## v1.8.31

- Add OpenTelemetry tracing support
- Refuse to start when a required parameter is set but empty
- Update dependencies

## v1.8.30

- build(deps): bump github.com/DataDog/datadog-api-client-go/v2
- build(deps): bump goreleaser/goreleaser from v2.18.0 to v2.18.1
- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0

## v1.8.29

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump goreleaser/goreleaser from v2.17.1 to v2.18.0

## v1.8.28

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- build(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1
- fix: bound all Datadog API calls with a timeout (#232)
- fix: bound requests to the Datadog API with a timeout (`STEADYBIT_EXTENSION_API_TIMEOUT`, default
- fix: bound the monitor discovery refresh with a timeout so a hanging Datadog API cannot stall the
- fix: prune step execution data that is retained when the matching `experiment-completed` event is
- fix: the monitor status check now backs off between retries and stops retrying once the caller's

## v1.8.27

- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0
- chore(deps): bump steadybit kits and drop Go patch pin (#230)
- chore(deps): pin goreleaser build toolchain to go1.26.6
- chore(deps): use go-version-file, drop patch pin (go 1.26) (#229)

## v1.8.26

- build(deps): bump github.com/DataDog/datadog-api-client-go/v2

## v1.8.25

- build(deps): bump goreleaser/goreleaser from v2.17.0 to v2.17.1
- feat: support filtering targets out of discovery
- fix: emit the monitor status metric immediately on Start

## v1.8.24

- chore(deps): update dependencies

## v1.8.23

- build(deps): bump github.com/DataDog/datadog-api-client-go/v2
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- build(deps): bump github.com/steadybit/event-kit/go/event_kit_api
- build(deps): bump github.com/steadybit/extension-kit
- build(deps): bump goreleaser/goreleaser from v2.16.0 to v2.17.0
- chore(deps): bump go to 1.26.5 (#224)
- chore: add Claude Code workflows (#215)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- ci: skip build on .trivyignore.yml-only changes [skip ci]
- feat(monitor status check): add fail early option (#211)
- fix(monitor status check): fail when monitor status is unknown (#216)
- fix(monitor status check): use past tense for fail-at-end message (#217)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#225)

## v1.8.25

- Use past tense ("had status") for the monitor status check failure message when "Fail early" is disabled, since the monitor status may have recovered by the time the failure is reported at the end of the step. The fail-early message keeps the present tense ("has status").

## v1.8.24

- Fix: the monitor status check no longer completes successfully when the monitor status cannot be determined (an unknown/no-data state, or a multi alert filter that matches no group). When an expected status is configured, an undeterminable status is now treated as a non-match, so "At least once" fails at the end and "All the time" reports a deviation.

## v1.8.23

- Add a "Fail early" option to the monitor status check. When enabled (the default, matching the previous behavior), the check fails as soon as a deviating status is observed. When disabled, the check keeps collecting events for the whole duration and only fails at the end of the step.

## v1.8.22

- build(deps): bump alpine from 3.23 to 3.24
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#208)

## v1.8.21

- build(deps): bump goreleaser/goreleaser from v2.15.4 to v2.16.0
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.8.20

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.8.19

- Bump Go to 1.26.3
- Update dependencies

## v1.8.18

- Bump Go to 1.26.2
- Update dependencies

## v1.8.17

- Bump Go to 1.25.9
- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.8.16

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.8.15

- Update dependencies

## v1.8.14

- Update dependencies

## v1.8.13

- Update dependencies

## v1.8.12

- Updated dependencies

## v1.8.11

- Updated dependencies
- Added an option to filter a multi alert monitor

## v1.8.10

- Handle event requests asynchronously, to avoid blocking the agent
- Update dependencies

## v1.8.9

- Use uid instead of name for user statement in Dockerfil
- Update dependencies

## v1.8.8

- Set new `Technology` property in extension description
- Update dependencies (go 1.23)

## v1.8.7

- Update dependencies (go 1.22)

## v1.8.6

- Update dependencies
- Use datadog API V2 for downtime creation

## v1.8.5

- Update dependencies

## v1.8.4

- update dependencies
- Fix warnings `Could not find step infos for step execution ...` in logs

## v1.8.3

- update dependencies

## v1.8.2

- Removed link to Steadybit homepage from event messages
- use discovery_kit_sdk for discoveries
- update dependencies

## v1.8.1

- Update dependencies
- Fix event creation when linux package is used

## v1.8.0

- Updated to use the new `steadybit/event-kit-api` version `1.3.0`
	- Requires Platform `>= 1.0.94`

## v1.7.10

- Possibility to exclude attributes from discovery

## v1.7.9

- expected status can be a list of status

## v1.7.8

- update dependencies
- added https_proxy support documentation

## v1.7.6

- migration to new unified steadybit actionIds and targetTypes

## v1.7.5

- update dependencies

## v1.7.4

- Add DateHappened to submitted DataDog events
- Correctly select StepExecution for event creation

## v1.7.3

- Add linux package build

## v1.7.2

- Added service tag to Datadog events

## v1.7.1

- Added DEBUG logging for monitor discovery

## v1.7.0

- Links to Datadogs monitors are now using the timeframe of the experiment execution.
- "Monitor Status Check" has a new parameter `Status Check Mode`. Supported values are `All the time` (default)
	and `At least once`.
- New Action to create a Downtime for a monitor during an experiment execution.
- Details about step executions are sent to Datadog as events.

## v1.6.0

- Monitor shouldn't have a blast radius
- Run as non-root user
- Update dependencies

## v1.5.0

- Print build information on extension startup.

## v1.4.0

- Support creation of a TLS server through the environment variables `STEADYBIT_EXTENSION_TLS_SERVER_CERT`
	and `STEADYBIT_EXTENSION_TLS_SERVER_KEY`. Both environment variables must refer to files containing the certificate
	and key in PEM format.
- Support mutual TLS through the environment variable `STEADYBIT_EXTENSION_TLS_CLIENT_CAS`. The environment must refer
	to a comma-separated list of files containing allowed clients' CA certificates in PEM format.

## v1.3.0

- Support for the `STEADYBIT_LOG_FORMAT` env variable. When set to `json`, extensions will log JSON lines to stderr.

## v1.2.1

- Also observe the events `experiment.execution.failed`, `experiment.execution.canceled`
	and `experiment.execution.errored` to report all relevant event types to Datadog.

## v1.2.0

- Reports events to Datadog to mark the start and end of experiments.

## v1.1.0

- Correctly mark duration parameter for status check action as required.
- Add monitor status widgets to the execution view.

## v1.0.0

- Initial release
