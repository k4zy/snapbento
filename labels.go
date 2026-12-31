package main

import "strings"

// Shared by the static HTML and the offline language switcher.
var labels = map[string][2]string{
	"inventory":  {"This preview could not be paired. Check the inventory.", "対応する画像を特定できませんでした。プレビュー一覧をご確認ください。"},
	"limit":      {"This comparison exceeds the image limits.", "画像の容量または画素数が上限を超えています。"},
	"file":       {"Check the image path and PNG file.", "画像のパスとPNGファイルをご確認ください。"},
	"title":      {"Visual review", "スクリーンショットの比較"},
	"scope":      {"Scope", "比較対象"},
	"all":        {"All", "すべて"},
	"changed":    {"Changed", "変更あり"},
	"new":        {"Added", "追加"},
	"deleted":    {"Deleted", "削除"},
	"unchanged":  {"Unchanged", "変更なし"},
	"error":      {"Errors", "エラー"},
	"resized":    {"Size changed", "サイズ変更"},
	"pixels":     {"pixels changed", "画素が変化"},
	"Before":     {"Before", "変更前"},
	"After":      {"After", "変更後"},
	"Diff":       {"Diff", "差分"},
	"Identical":  {"Identical", "変更なし"},
	"id":         {"Preview ID", "プレビューID"},
	"summary":    {"Summary only · Images exceed the size limit. Open index.html in the full report to see them.", "容量の上限を超えたため、結果のみ表示しています。画像はフル版の index.html で確認できます。"},
	"compact":    {"Small previews · See index.html for originals and unchanged images.", "縮小版です。原寸の画像と変更のない画像は index.html で確認できます。"},
	"pink":       {"Pink shows changed pixels.", "ピンクの部分が変わりました。"},
	"zoom":       {"Select an image to zoom in.", "画像を選ぶと拡大できます。"},
	"swipe":      {"Swipe to compare.", "横にスワイプして比較できます。"},
	"search":     {"Find a preview by name or ID", "名前やIDで検索"},
	"filters":    {"Filter previews", "プレビューの絞り込み"},
	"language":   {"Language", "表示言語"},
	"empty":      {"No matches. Try another name or filter.", "見つかりませんでした。検索語や絞り込みを変えてみてください。"},
	"none":       {"No previews to compare.", "比較できるプレビューがありません。"},
	"close":      {"Close", "閉じる"},
	"large":      {"Enlarged preview", "拡大プレビュー"},
	"incomplete": {"Some previews are missing. Check the capture log.", "プレビューがそろっていません。撮影ログをご確認ください。"},
	"failed":     {"Couldn’t compare this preview. Check the source images and capture log.", "比較できませんでした。元の画像と撮影ログをご確認ください。"},
	"details":    {"Diagnostic details", "エラーの詳細"},
	"prev":       {"Previous", "前へ"},
	"next":       {"Next", "次へ"},
	"sidebar":    {"Preview list", "プレビュー一覧"},
	"toggleList": {"Previews", "一覧"},
	"omitted":    {"unchanged previews omitted in compact PR report. Open index.html to view all.", "件の変更なしプレビューは縮小版では省略されています。すべて確認するには index.html を開いてください。"},
	"shortcuts":  {"Use ↑/↓ or J/K to switch previews.", "↑/↓ または J/K で切り替えできます。"},
}

// Keep the original diagnostic alongside a localized explanation.
func (c card) Issue() string {
	switch {
	case strings.Contains(c.Error, "inventory"), strings.Contains(c.Error, "provider"), strings.Contains(c.Error, "duplicate ID"):
		return "inventory"
	case strings.Contains(c.Error, "budget"), strings.Contains(c.Error, "canvas too large"):
		return "limit"
	case strings.Contains(c.Error, "image"), strings.Contains(c.Error, "png:"):
		return "file"
	}
	return "failed"
}
