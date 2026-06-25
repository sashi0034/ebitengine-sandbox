# Ebitengine Sandbox

Ebitengineの デモ置き場です。各デモは `demos/` 配下に分けています。

## デモ一覧

- `demos/material-icons`: Material Design Icons の TTF を読み込み、アイコンフォントを描画するデモ

## 起動

```sh
go run ./demos/material-icons
```

## Material Iconsデモでやっていること

- `demos/material-icons/assets/materialdesignicons-webfont.ttf` を `go:embed` で埋め込む
- 埋め込んだTTFを `opentype.Parse` で読み込む
- アイコンをUnicode文字として `text.Draw` で直接描画する
- フォントから一度 `ebiten.Image` を作る
- 作った画像を `DrawImage` で拡大、回転、半透明、色変更して描画する

## フォントとCSSについて

描画だけなら `demos/material-icons/assets/materialdesignicons-webfont.ttf` だけで足ります。

ただし、アイコン名から Unicode コードポイントを調べるには `demos/material-icons/assets/materialdesignicons.css` が必要です。たとえばCSSには次のような対応が入っています。

```css
.mdi-home::before {
  content: "\F02DC";
}
```

Go 側ではこの値を `\U000F02DC` のような rune として使っています。

Web 用の `.woff`、`.woff2`、`.eot` はこの Ebitengine デモでは不要です。
