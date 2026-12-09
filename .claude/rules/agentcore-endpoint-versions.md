---
paths:
  - "deploy.go"
  - "deploy_test.go"
  - "delete.go"
  - "ecr_images.go"
  - "endpoint_wait.go"
  - "endpoint_wait_test.go"
  - "rollback.go"
---

# AgentCore エンドポイントのバージョン取得

## `ListAgentRuntimeEndpoints` は `LiveVersion` / `TargetVersion` を埋めない

SDK の `types.AgentRuntimeEndpoint` にはこの2フィールドが存在し、AWS 公式 API リファレンスの Response Syntax にも `liveVersion` / `targetVersion` が載っている。しかし `types.AgentRuntimeEndpoint` の8フィールド中、**required マークが付いていない唯一の2つがこの2フィールド**であり、List 系 API は実際には値を返さない（`ecr_images.go` が同じ理由で `GetAgentRuntimeEndpoint` を個別に呼んでいる）。

エンドポイントが参照中のバージョンが必要なときは、`ListAgentRuntimeEndpoints` で名前を列挙し、各名前について `GetAgentRuntimeEndpoint` を呼ぶ。List のレスポンスから直接読んではいけない。

この罠が `deploy --keep-versions` で踏まれると、削除してはいけないバージョン（他エンドポイントが現に配信しているバージョン、ロールバック先）が保護対象から漏れて不可逆に消える。`deploy_test.go` の `ListAgentRuntimeEndpoints` モックが `Name` のみを返しているのは、この実 API 挙動を再現して保護ロジックの回帰を検出するためであり、値を足すとテストが実装より弱くなる。

`GetAgentRuntimeEndpoint` が1つでも失敗したら削除を一切行わない。保護集合が不完全なまま削除すると、エンドポイントが現に配信しているバージョンを消す。`ecr_images.go` は同じ失敗を警告して継続するが、あちらは取りこぼしが表示上の問題で済むので事情が違う。

## `deploy --keep-versions` の prune は best-effort

`deleteOldVersions` が error を返さないのは意図的。prune は deploy 本体の後処理（dbt の post_hook / ワークフローの post_process に相当するもの、というのがこのリポジトリのオーナーの解釈）であり、エンドポイント更新が成功した後に掃除だけ失敗しても deploy を失敗扱いにはしない。権限不足・スロットリング・バージョン一覧の取得失敗はすべて warn ログにして継続する。

lambroll の `deleteVersions` は1件目の削除失敗で即 return するが、acrun は全候補を試行する。Throttling が1件出ただけで残りのバージョンが溜まり続けるのを避けるため、この点だけ意図的に逸脱している。

## `deploy --keep-versions` の dry-run は保持枠を1つ予約する

`deleteOldVersions` の `keepFromListed` が dry-run のときだけ `KeepVersions - 1` になるのは、dry-run では `UpdateAgentRuntime` を呼ばないため、これからデプロイされる新バージョンが `ListAgentRuntimeVersions` の結果に含まれないから。減算しないと dry-run は実行時より1つ少ないバージョンしか削除予定に挙げず、「消えない」と表示されたバージョンが実行時に消える。

`deploy_test.go` の `deployedVersionPages()` と `notYetDeployedVersionPages()` はこの1バージョン差を表現していて、両者の削除対象が一致することを検証している。

## endpoint の READY 待ちは prune の後に置く

`Deploy` は endpoint を更新したあと、`deleteOldVersions`（`--keep-versions` の prune）を先に呼び、そのあとで `waitAgentRuntimeEndpointServing` を呼ぶ。更新直後の endpoint は UPDATING で、`TargetVersion` が新しい version、`LiveVersion` が直前まで配信していた version になっている。prune はこの2つを保護する。READY を待ってから prune すると `LiveVersion` が新しい version だけになり、直前まで配信していた version（rollback 先）が保護から外れて消える。dry-run は endpoint を更新しないので、dry-run の予測とも食い違う。

`deploy_test.go` の `deployedEndpoint` は、更新後の最初の読み取りを prune 用に既存の値で返し、2回目以降を READY として返すことで、この順序を固定している。

## endpoint の状態の待ち方

AWS は `TargetVersion` を更新中にしか返さず、更新が終わると `LiveVersion` だけになる（sandbox で確認）。そのため更新後の完了は「READY かつ `LiveVersion` が送った version」で判定する（`waitAgentRuntimeEndpointServing`）。Update 直後の Get がすでに UPDATING になっているかは確かめていないので、READY だけでは判定しない。

- 更新前は CREATING / UPDATING を抜けるまで待つだけで、READY は要求しない（`waitAgentRuntimeEndpointSettled`）。`*_FAILED` の endpoint を再 deploy で直せるようにするため。
- rollback は、更新中の endpoint を待ってから現在の version を決める。待つ前に決めると、進行中の `TargetVersion` を現在の version とみなし、その更新が失敗しても「すでにその version」として何もせずに終わる。
- 更新後に `CREATE_FAILED` / `UPDATE_FAILED` になったら、`FailureReason` を付けてエラーにする。
- delete は CREATING / UPDATING を抜けるのを待つだけで、失敗状態でも削除に進む。
- `GetAgentRuntimeEndpoint` が AccessDenied のときは、警告を出して待たずに進む。`createOrUpdateAgentRuntimeEndpoint` は AccessDenied を「endpoint がない」とみなして作成に進むので、その権限がない利用者の deploy を待ちで失敗させないため。

## 更新後の待ちが取り違えうる場面（未対処）

`LiveVersion` だけでは、次の2つを見分けられない。どちらも実機では確かめていない。

- 同じ endpoint に別の deploy / rollback が重なり、自分の更新が反映された直後に上書きされた場合。READY で別の version を配信し続けるので、`--wait-duration` まで待ってタイムアウトのエラーになる。endpoint 自体は正常。
- 前回 `UPDATE_FAILED` だった endpoint を更新した直後に、Get が古い `UPDATE_FAILED` を返した場合。今回の更新が成功していてもエラーになる。最初の読み取りは `--polling-interval` 後なので起きにくいと見ている。
