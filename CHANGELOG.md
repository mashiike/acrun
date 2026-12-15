# Changelog

## [v0.10.0](https://github.com/mashiike/acrun/compare/v0.9.4...v0.10.0) - 2026-12-15

- Bump aws-sdk-go-v2 modules to latest (cpuConfigurations, workloadIdentityTemplateArn) by @mashiike in https://github.com/mashiike/acrun/pull/175
- Apply tags changes on deploy and show them in diff by @mashiike in https://github.com/mashiike/acrun/pull/176
- feat: support metadataConfiguration in the agent runtime definition by @mashiike in https://github.com/mashiike/acrun/pull/180
- chore(deps): bump github.com/fujiwara/tfstate-lookup from 1.12.2 to 1.12.3 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/179
- chore(deps): bump reviewdog/action-actionlint from 1.84.1 to 1.85.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/178
- fix: address review findings before v0.10.0 by @mashiike in https://github.com/mashiike/acrun/pull/181
- fix(rollback): read LiveVersion when the endpoint is not updating by @mashiike in https://github.com/mashiike/acrun/pull/182
- feat: wait for the agent runtime endpoint in deploy, rollback and delete by @mashiike in https://github.com/mashiike/acrun/pull/183
- Add an end-to-end CI test against AWS Emulator by @mashiike in https://github.com/mashiike/acrun/pull/185
- chore(deps): bump github.com/klauspost/compress from 1.19.2 to 1.20.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/184
- Pass action inputs to scripts through environment variables by @mashiike in https://github.com/mashiike/acrun/pull/186

## [v0.9.4](https://github.com/mashiike/acrun/compare/v0.9.3...v0.9.4) - 2026-12-01

- chore(deps): bump the aws-sdk-go-v2 group across 1 directory with 5 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/170
- chore: Regenerate union type code after SDK update by @github-actions[bot] in https://github.com/mashiike/acrun/pull/172
- chore(deps): bump reviewdog/action-actionlint from 1.81.2 to 1.84.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/167
- chore(deps): bump peter-evans/create-pull-request from 8.1.1 to 8.1.3 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/166
- chore(deps): bump actions/setup-go from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/168
- chore(deps): bump github.com/fujiwara/tfstate-lookup from 1.12.1 to 1.12.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/161
- chore(deps): bump github.com/alecthomas/kong from 1.16.1 to 1.17.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/163
- chore(deps): bump github.com/itchyny/gojq from 0.12.19 to 0.12.20 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/162
- chore(deps): bump the aws-sdk-go-v2 group with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/173
- chore(deps): bump golang.org/x/tools from 0.52.0 to 0.53.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/174

## [v0.9.3](https://github.com/mashiike/acrun/compare/v0.9.2...v0.9.3) - 2026-11-27

- feat(codegen): generate converters for every reachable union type by @mashiike in https://github.com/mashiike/acrun/pull/155
- chore(deps): bump Songmu/tagpr from 1.21.4 to 1.22.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/159
- chore(deps): bump reviewdog/action-actionlint from 1.81.1 to 1.81.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/157
- chore(deps): bump go.opentelemetry.io/otel/sdk from 1.45.0 to 1.47.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/164
- feat(codegen): support HooksConfiguration (struct containing a union at the top level) by @mashiike in https://github.com/mashiike/acrun/pull/169

## [v0.9.2](https://github.com/mashiike/acrun/compare/v0.9.1...v0.9.2) - 2026-11-06

- chore(deps): bump Songmu/tagpr from 1.20.3 to 1.21.4 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/149
- chore(deps): bump reviewdog/action-golangci-lint from 2.10.0 to 2.10.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/143

## [v0.9.1](https://github.com/mashiike/acrun/compare/v0.9.0...v0.9.1) - 2026-11-06

- chore(deps): bump golang.org/x/tools from 0.49.0 to 0.52.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/144
- chore(deps): bump reviewdog/action-actionlint from 1.73.4 to 1.81.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/153
- chore(deps): bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/148
- chore(deps): bump the aws-sdk-go-v2 group across 1 directory with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/135
- chore(deps): bump google.golang.org/grpc from 1.83.1 to 1.83.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/134
- chore(deps): bump go.opentelemetry.io/otel/sdk from 1.44.0 to 1.45.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/137
- chore(deps): bump github.com/Songmu/prompter from 0.5.1 to 1.0.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/151
- chore(deps): bump github.com/go-jose/go-jose/v4 from 4.1.4 to 4.1.6 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/152

## [v0.9.0](https://github.com/mashiike/acrun/compare/v0.8.2...v0.9.0) - 2026-09-08

- feat(deploy): add --keep-versions to prune old agent runtime versions by @mashiike in https://github.com/mashiike/acrun/pull/131
- chore(ci): drop the misspell reviewdog job by @mashiike in https://github.com/mashiike/acrun/pull/133
- chore(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/130
- chore(deps): bump Songmu/tagpr from 1.20.2 to 1.20.3 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/128
- chore(deps): bump the aws-sdk-go-v2 group across 1 directory with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/129
- chore(deps): bump reviewdog/action-actionlint from 1.73.2 to 1.73.4 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/127

## [v0.8.2](https://github.com/mashiike/acrun/compare/v0.8.1...v0.8.2) - 2026-09-02

- chore(deps): bump golang.org/x/tools from 0.45.0 to 0.47.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/105
- chore(deps): bump the aws-sdk-go-v2 group with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/104
- chore(deps): bump goreleaser/goreleaser-action from 7.0.0 to 7.2.3 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/103
- chore(deps): bump actions/setup-go from 6.4.0 to 6.5.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/102
- chore(deps): bump Songmu/tagpr from 1.18.2 to 1.20.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/101
- chore(deps): bump reviewdog/action-actionlint from 1.71.0 to 1.72.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/99
- chore(deps): bump actions/checkout from 6.0.2 to 7.0.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/100
- chore: Regenerate union type code after SDK update by @github-actions[bot] in https://github.com/mashiike/acrun/pull/107
- chore(deps): bump the aws-sdk-go-v2 group with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/108
- chore(deps): bump google.golang.org/grpc from 1.81.1 to 1.82.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/115
- chore(deps): bump the aws-sdk-go-v2 group with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/120
- chore(deps): bump github.com/mattn/go-isatty from 0.0.22 to 0.0.24 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/122
- chore(deps): bump golang.org/x/tools from 0.47.0 to 0.49.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/123
- chore(deps): bump actions/checkout from 7.0.0 to 7.0.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/110
- chore(deps): bump actions/setup-go from 6.5.0 to 7.0.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/111
- chore(deps): bump Songmu/tagpr from 1.20.0 to 1.20.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/119
- chore(deps): bump github.com/alecthomas/kong from 1.15.0 to 1.16.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/121
- chore(deps): bump reviewdog/action-actionlint from 1.72.0 to 1.73.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/118
- chore(deps): bump google.golang.org/grpc from 1.82.1 to 1.83.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/125
- fix(codegen): generate consistent nil for map-typed test values by @mashiike in https://github.com/mashiike/acrun/pull/126

## [v0.8.1](https://github.com/mashiike/acrun/compare/v0.8.0...v0.8.1) - 2026-06-26
- chore(deps): bump github.com/alecthomas/kong from 1.13.0 to 1.14.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/77
- chore(deps): bump golang.org/x/tools from 0.40.0 to 0.42.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/76
- chore(deps): bump reviewdog/action-actionlint from 1.69.1 to 1.70.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/74
- chore(deps): bump peter-evans/create-pull-request from 8.0.0 to 8.1.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/72
- chore(deps): bump actions/checkout from 6.0.1 to 6.0.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/70
- chore(deps): bump actions/setup-go from 6.1.0 to 6.2.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/67
- chore(deps): bump Songmu/tagpr from 1.10.0 to 1.15.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/75
- chore(deps): bump the aws-sdk-go-v2 group with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/65
- chore(deps): bump go.opentelemetry.io/otel/sdk from 1.39.0 to 1.43.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/94
- chore(deps): bump the aws-sdk-go-v2 group across 1 directory with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/83
- chore(deps): bump golang.org/x/tools from 0.42.0 to 0.43.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/88
- chore(deps): bump reviewdog/action-actionlint from 1.70.0 to 1.71.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/79
- chore(deps): update all dependencies and bump Go to 1.26.0 by @mashiike in https://github.com/mashiike/acrun/pull/98
- chore(deps): bump actions/setup-go from 6.2.0 to 6.4.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/97
- chore(deps): bump Songmu/tagpr from 1.15.0 to 1.18.2 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/95
- chore(deps): bump goreleaser/goreleaser-action from 6.4.0 to 7.0.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/82
- chore(deps): bump reviewdog/action-golangci-lint from 2.8.0 to 2.10.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/87
- chore(deps): bump peter-evans/create-pull-request from 8.1.0 to 8.1.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/96

## [v0.8.0](https://github.com/mashiike/acrun/compare/v0.7.0...v0.8.0) - 2025-12-24
- fix log type by @mashiike in https://github.com/mashiike/acrun/pull/60
- feat: add ecr-images command for ecrm integration by @mashiike in https://github.com/mashiike/acrun/pull/63
- chore(deps): bump the aws-sdk-go-v2 group with 3 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/62

## [v0.7.0](https://github.com/mashiike/acrun/compare/v0.6.1...v0.7.0) - 2025-12-16
- add --profile --region --[no-]color flags and fix init command by @mashiike in https://github.com/mashiike/acrun/pull/57
- chore(deps): bump Songmu/tagpr from 1.9.0 to 1.10.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/52
- chore(deps): bump peter-evans/create-pull-request from 7.0.11 to 8.0.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/53
- chore(deps): bump golang.org/x/tools from 0.39.0 to 0.40.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/55

## [v0.7.0](https://github.com/mashiike/acrun/compare/v0.6.1...v0.7.0) - 2025-12-16
- add --profile --region --[no-]color flags and fix init command by @mashiike in https://github.com/mashiike/acrun/pull/57
- chore(deps): bump Songmu/tagpr from 1.9.0 to 1.10.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/52
- chore(deps): bump peter-evans/create-pull-request from 7.0.11 to 8.0.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/53

## [v0.6.1](https://github.com/mashiike/acrun/compare/v0.6.0...v0.6.1) - 2025-12-12
- fix deploy by @mashiike in https://github.com/mashiike/acrun/pull/47
- Bump golang.org/x/tools from 0.38.0 to 0.39.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/46
- Bump actions/checkout from 4.2.2 to 6.0.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/42
- Bump the aws-sdk-go-v2 group with 6 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/44
- Bump peter-evans/create-pull-request from 7.0.9 to 7.0.11 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/43
- Bump github.com/itchyny/gojq from 0.12.17 to 0.12.18 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/45
- Bump actions/setup-go from 5.5.0 to 6.1.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/39
- Bump reviewdog/action-actionlint from 1.68.0 to 1.69.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/40
- chore: Regenerate union type code after SDK update by @github-actions[bot] in https://github.com/mashiike/acrun/pull/49
- AutoCode Generation fix by @mashiike in https://github.com/mashiike/acrun/pull/50

## [v0.6.0](https://github.com/mashiike/acrun/compare/v0.5.0...v0.6.0) - 2025-11-28
- Bump github.com/fujiwara/tfstate-lookup from 1.7.1 to 1.8.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/35
- Bump golang.org/x/crypto from 0.43.0 to 0.45.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/34
- Bump actions/checkout from 5.0.0 to 5.0.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/32
- Bump the aws-sdk-go-v2 group across 1 directory with 4 updates by @dependabot[bot] in https://github.com/mashiike/acrun/pull/37
- Bump reviewdog/action-misspell from 1.26.3 to 1.27.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/30
- Bump github.com/alecthomas/kong from 1.12.1 to 1.13.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/33
- Auto-generate union type conversion code and tests by @mashiike in https://github.com/mashiike/acrun/pull/38

## [v0.5.0](https://github.com/mashiike/acrun/compare/v0.4.0...v0.5.0) - 2025-10-27
- feat: add RequestHeaderConfiguration by @mashiike in https://github.com/mashiike/acrun/pull/27
- feat: go mod update by @mashiike in https://github.com/mashiike/acrun/pull/29

## [v0.4.0](https://github.com/mashiike/acrun/compare/v0.3.1...v0.4.0) - 2025-10-27
- fix: init no set Qualifier by @mashiike in https://github.com/mashiike/acrun/pull/24
- feat: Add flags --ext-str and --ext-code for jsonnet config by @mashiike in https://github.com/mashiike/acrun/pull/26

## [v0.3.1](https://github.com/mashiike/acrun/compare/v0.3.0...v0.3.1) - 2025-10-20
- set mager version tag, require credentials by @mashiike in https://github.com/mashiike/acrun/pull/22

## [v0.3.0](https://github.com/mashiike/acrun/compare/v0.2.2...v0.3.0) - 2025-10-20
- fix test action by @mashiike in https://github.com/mashiike/acrun/pull/18
- test: more test by @mashiike in https://github.com/mashiike/acrun/pull/20
- update: README.md and AGENTS.md by @mashiike in https://github.com/mashiike/acrun/pull/21

## [v0.2.2](https://github.com/mashiike/acrun/compare/v0.2.1...v0.2.2) - 2025-10-17

## [v0.2.1](https://github.com/mashiike/acrun/compare/v0.2.0...v0.2.1) - 2025-10-17
- no prerelease by @mashiike in https://github.com/mashiike/acrun/pull/14

## [v0.2.0](https://github.com/mashiike/acrun/compare/v0.1.0...v0.2.0) - 2025-10-17
- Feature/separate gocredentials by @mashiike in https://github.com/mashiike/acrun/pull/12

## [v0.1.0](https://github.com/mashiike/acrun/compare/v0.0.1...v0.1.0) - 2025-10-17
- update README.md by @mashiike in https://github.com/mashiike/acrun/pull/8
- Feature/actions.yml by @mashiike in https://github.com/mashiike/acrun/pull/10
- Feature/fix tagpr by @mashiike in https://github.com/mashiike/acrun/pull/11

## [v0.0.1](https://github.com/mashiike/acrun/commits/v0.0.1) - 2025-10-17
- Bump Songmu/tagpr from 1.8.4 to 1.9.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/4
- Bump actions/checkout from 4.3.0 to 5.0.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/2
- Bump actions/setup-go from 5.5.0 to 6.0.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/1
- Bump github.com/stretchr/testify from 1.10.0 to 1.11.1 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/6
- Bump github.com/google/go-cmp from 0.6.0 to 0.7.0 by @dependabot[bot] in https://github.com/mashiike/acrun/pull/5
