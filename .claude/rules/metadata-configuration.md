---
paths:
  - "aws.go"
  - "deploy.go"
  - "diff.go"
  - "init.go"
---

# metadataConfiguration（Create になく、Update と Get にある項目）

## なぜ AgentRuntime に1項目だけ足しているか

`AgentRuntime` は `CreateAgentRuntimeInput` を埋め込み、`MetadataConfiguration` だけを足した型。SDK では `MetadataConfiguration` が `UpdateAgentRuntimeInput` と `GetAgentRuntimeOutput` にあり、`CreateAgentRuntimeInput` にはない。Create・Update・Get の項目を突き合わせたとき、設定値で Update にだけあるのはこの1つだった。Create になく Update にある項目を一般化する仕組み（分類表、項目ごとの reconciler）は保守性が悪いとして採っていない。

## AWS 側の振る舞い（2026-12 にサンドボックスで確認）

- Create は既定で `requireMMDSV2: true` の runtime を作る
- Update で `requireMMDSV2=false` を送ると `ValidationException`（MMDSv1 は廃止済み）
- 項目を省いた Update は true のまま
- Get は `metadataConfiguration: {requireMMDSV2: true}` を返す（確認したのは新規作成した runtime だけ）

## 定義に書いていないときは既存挙動と同じにする

Get がこの項目を返すので、`newAgentRuntimeFromResponse` の結果に値が入る。

- `diff.go`: ローカルの定義に `metadataConfiguration` がないときは、リモート側の値を nil にしてから比べる。そうしないと、定義に書いていない全員の diff に差分が出て、`--exit-code` が 2 を返す。`tags` の「定義にあるときだけ比べる」と同じ形。
- `init.go`: 書き出す定義から落とす。init で作った定義にこの項目が入ると、全員の定義に入ってしまうため。
- `deploy.go`: Create には `&agentRuntime.CreateAgentRuntimeInput` だけを渡す。値があれば警告を出す。Update には `newUpdateAgentRuntimeInput` が定義の JSON から詰めるので、値がなければ送られない。

## SDK が Create に足したときの検知

`aws_test.go` の `TestCreateAgentRuntimeInputHasNoMetadataConfiguration` が reflect で `CreateAgentRuntimeInput.MetadataConfiguration` がないことを確かめる。SDK がこの項目を Create に足しても、埋め込みの外側の `AgentRuntime.MetadataConfiguration` が優先されるのでコンパイルは通り、Create に値が渡らないまま動き続ける。このテストが唯一の検知手段で、dependabot の SDK 更新 PR で落ちる。落ちたら `AgentRuntime.MetadataConfiguration` と上の特別扱いを外す。
