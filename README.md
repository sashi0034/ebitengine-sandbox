# Ebitengine Sandbox

Ebitengineの デモ置き場です。各デモは `sanbox/` 配下に分けています。

## デモ一覧

- `sanbox/material-icons`: Material Design Icons の TTF を読み込み、アイコンフォントを描画するデモ
- `sanbox/iter-message-window`: `iter.Pull` のコルーチンでゲームのメッセージウィンドウを進めるデモ
- `sanbox/goroutine-tasks`: goroutineで進むタスクをEbitengineの`Update`で回収し、キュー、同時実行数、キャンセルを制御するデモ
- `sanbox/live-reload`: `air` で Go ソース変更を検知し、Ebitengine アプリを再ビルド・再起動するデモ
- `sanbox/toml-hot-reload`: TOMLファイルでゲーム用パラメータを定義し、実行中にホットリロードするデモ

## 起動

```sh
go run ./sanbox/material-icons
go run ./sanbox/iter-message-window
go run ./sanbox/goroutine-tasks
go run ./sanbox/live-reload
go run ./sanbox/toml-hot-reload
```

## iterコルーチンのメッセージウィンドウデモ

`iter.Seq[struct{}]` を台本として書き、`iter.Pull` で作った `next()` を Ebitengine の `Update` から1フレームずつ呼び出します。
コルーチンは戻り値を使わず、`Game` が持つメッセージ状態を書き換えてから `yield(struct{}{})` で一時停止します。
台詞のタイプライター表示、クリック待ち、短い間のような演出を、状態機械を大きくせずに上から下へ読める処理として書くデモです。
標準ライブラリの `iter` を使うため Go 1.23 以降が必要です。

```sh
go run ./sanbox/iter-message-window
```

- `Space` / `Enter`: 台詞送り。表示中なら待ち位置までスキップ
- `A`: オート送りの切り替え
- `R`: 最初から再生
- `Esc` / `Q`: 終了

## TOMLホットリロードデモ

`sanbox/toml-hot-reload/game.toml` を編集すると、アプリを再起動せずに次のようなゲーム用パラメータが反映されます。

- `player.speed`, `player.radius`, `player.color`
- `bullet.speed`, `bullet.cooldown_ms`, `bullet.radius`, `bullet.color`
- `enemy.count`, `enemy.speed`, `enemy.radius`, `enemy.color`
- `world.background`, `world.grid_color`

```sh
go run ./sanbox/toml-hot-reload
```

起動中に `enemy.count` や `bullet.cooldown_ms`、各 `color` を変えると、画面内の敵数、弾の発射間隔、色がそのまま変わります。TOMLが壊れている間は直前の有効な設定で動き続け、画面下にエラーを表示します。

## airでライブリロード

`air` を入れてから、リポジトリルートで起動します。

```sh
go install github.com/air-verse/air@latest
air -c .air.toml
```

`sanbox/live-reload/main.go` の `moodText` や `accentColor` を変更すると、`air` が再ビルドして Ebitengine のウィンドウを再起動します。

Ebitengine はプロセス内ホットスワップではなくアプリ再起動になるため、リロード時にウィンドウはいったん閉じて開き直します。

### air中 に VS Codeでデバッグ

このリポジトリの `.air.toml` は `dlv exec` でアプリを起動するようにしてあります。
`air -c .air.toml` を起動したあと、VS Code の Run and Debug で `Attach to Air/Delve (live-reload)` を選ぶと、`sanbox/live-reload/main.go` に置いたブレークポイントで停止できます。

コードを保存して `air` が再起動したあとは、VS Code のデバッグ接続も切れるため、同じ構成で再度 Attach してください。

## Goroutine Tasksデモの操作

- `Space`: タスクを1つ追加
- `Enter`: タスクを4つ追加
- `C`: 実行中の最新タスクをキャンセル
- `R`: リセット
- `Up` / `Down`: 同時実行数を変更

## Material Iconsデモでやっていること

- `sanbox/material-icons/assets/materialdesignicons-webfont.ttf` を `go:embed` で埋め込む
- 埋め込んだTTFを `opentype.Parse` で読み込む
- アイコンをUnicode文字として `text.Draw` で直接描画する
- `"\U000F02DC \U000F02D1"` のように文字列リテラルへコードポイントを直接埋め込んで描画する
- `text.NewMultiFace` で通常フォントにないコードポイントをアイコンフォントへフォールバックする
- フォントから一度 `ebiten.Image` を作る
- 作った画像を `DrawImage` で拡大、回転、半透明、色変更して描画する

## フォントとCSSについて

描画だけなら `sanbox/material-icons/assets/materialdesignicons-webfont.ttf` だけで足ります。

ただし、アイコン名から Unicode コードポイントを調べるには `sanbox/material-icons/assets/materialdesignicons.css` が必要です。たとえばCSSには次のような対応が入っています。

```css
.mdi-home::before {
  content: "\F02DC";
}
```

Go 側ではこの値を `\U000F02DC` のような rune として使っています。

文字列に直接埋め込む場合は次のように書けます。

```go
text.Draw(screen, "\U000F02DC \U000F02D1 \U000F04CE", iconFace, x, y, color.White)
```

通常テキストとアイコンを混ぜる場合は、通常テキスト用フォントとアイコン用フォントを分けて描くのが安全です。

`text/v2` の `text.NewMultiFace` を使うと、1つの文字列を描画しながら通常フォントにない文字だけアイコンフォントへフォールバックできます。

```go
normalFace := &text.GoTextFace{Source: normalSource, Size: 22}
iconFace := &text.GoTextFace{Source: iconSource, Size: 34}
mixedFace, err := text.NewMultiFace(normalFace, iconFace)

text.Draw(screen, "Home \U000F02DC  Star \U000F04CE", mixedFace, op)
```

Web 用の `.woff`、`.woff2`、`.eot` はこの Ebitengine デモでは不要です。
