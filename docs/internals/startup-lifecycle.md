# 起動・Snapshot・Fork の処理と計測の読み方

現行ソースの処理を追うための見取り図です。API の境界は
[アーキテクチャ](../v04-generated-go-architecture.md)と
[Snapshot 契約](../decisions/snapshot-product-contract.md)を参照してください。
過去の計測や試作結果は [History](../history/README.md) にあります。

## まず区別する3種類の状態

| 状態 | 中身 | 再利用の単位 |
|---|---|---|
| プログラムの初期メモリ画像 | 生成コードが MariaDB 実行前に配置する初期データ | プロセスで共有し、各 DB の書き込みは分離 |
| アプリの Snapshot | schema と seed を反映した DB の不変のプロセス内ベースライン | 同じ baseline から複数の子へ、書き込みを分離して利用 |
| 起動後の実行状態 | InnoDB 内部構造、バッファ、ロック、スレッド、接続 | 各子で作り直す |

プログラムの初期メモリ画像はアプリの Snapshot でも、起動済みの InnoDB の
メモリを保存したものでもありません。

## 全体の流れ

```mermaid
flowchart TD
  A[Fresh: 実行メモリと空の仮想 FS を準備] --> B[MariaDB 起動・管理対象の構造を作成]
  B --> C[利用者の schema と seed を投入]
  C --> D[通常の Snapshot: 接続を退役させ capture]
  D --> E[元 DB を停止して不変のベースラインを保持]
  E --> F[Fork: 子の枠と所有を確保]
  F --> G[子専用の仮想 FS と実行メモリを準備]
  G --> H[MariaDB 起動・管理対象の構造を検証]
  H --> I[ready: 接続と SQL]
  I --> J[Close: 停止と資源の回収]
```

通常の Snapshot は成功時に元 DB を消費します。受理後の失敗でも消費される場合が
あり、事前条件の拒否とは区別します。元 DB とその idle 接続を残したい場合は、
[Go `KeepDatabase`](../go-reference.md#keepdatabase) または
[Python `keep_database=True`](../python-reference.md#keep-database) の別経路を使います。

## Fork でベースラインを使う場所

1. 容量枠を確保し、Snapshot の所有状態と guest の識別を確認します。
2. 子の仮想 FS にベースラインのブロックを接続し、子専用の書き込み領域を用意します。
   毎回 DB ファイル全体をコピーするわけではありません。
3. 初期メモリ画像を使って子の実行メモリを準備し、新しい MariaDB インスタンスを起動します。
   仮想 FS にファイルを接続することと、MariaDB が中身を開いて読むことは別の工程です。
4. 現行ソースでは Fresh で `mysql.proc` と標準のエンジン独立統計テーブルを作り、
   Fork では既存構造を検証します。不整合を黙って修復しません。
   ready 後も接続や SQL に応じて必要なデータを読み込みます。

## 計測を解釈する際の境界

- `Start` / `Fork` から ready までと、同じ schema・seed で同じ SQL を実行できるまでを
  分けます。Fresh の migration/seed と Fork の baseline 準備費用を記録します。
- 初期画像の初回作成を、別条件の warm Fork と混ぜません。並列の工程時間や、別々に求めた
  中央値を足して wall time にしません。
- stack、ログや追加カウンタを取った診断と、通常の速度計測を分けます。
- Close の返却、実行停止、資源回収も別の境界です。同期 Close と Go の `CloseAsync` の
  返却を同じ指標にせず、最後に回収が完了したかを確認します。
  経過時間、CPU、仮想メモリ、RSS は別の量です。
