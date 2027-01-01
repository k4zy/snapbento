package main

import "strings"

// Shared by the static HTML and the offline language switcher.
var labels = map[string][2]string{
	"inventory":     {"This preview could not be paired. Check the inventory.", "対応する画像を特定できませんでした。プレビュー一覧をご確認ください。"},
	"limit":         {"This comparison exceeds the image limits.", "画像の容量または画素数が上限を超えています。"},
	"file":          {"Check the image path and PNG file.", "画像のパスとPNGファイルをご確認ください。"},
	"title":         {"Visual review", "スクリーンショットの比較"},
	"all":           {"All", "すべて"},
	"changed":       {"Changed", "変更あり"},
	"new":           {"Added", "追加"},
	"deleted":       {"Deleted", "削除"},
	"unchanged":     {"Unchanged", "変更なし"},
	"error":         {"Errors", "エラー"},
	"resized":       {"Size changed", "サイズ変更"},
	"pixels":        {"pixels changed", "画素が変化"},
	"Before":        {"Before", "変更前"},
	"After":         {"After", "変更後"},
	"Diff":          {"Diff", "差分"},
	"Identical":     {"Identical", "変更なし"},
	"id":            {"Preview ID", "プレビューID"},
	"summary":       {"Summary only for this preview · Images omitted due to PR limits. Open index.html to view them.", "PR の上限により、このプレビューは画像を省略し結果のみ表示しています。画像は index.html で確認できます。"},
	"zoom":          {"Select an image to zoom in.", "画像を選ぶと拡大できます。"},
	"search":        {"Find a preview by name or ID", "名前やIDで検索"},
	"filters":       {"Filter previews", "プレビューの絞り込み"},
	"language":      {"Language", "表示言語"},
	"empty":         {"No matches. Try another name or filter.", "見つかりませんでした。検索語や絞り込みを変えてみてください。"},
	"noChanges":     {"No visual differences.", "画像の差分はありません。"},
	"none":          {"No previews to compare.", "比較できるプレビューがありません。"},
	"close":         {"Close", "閉じる"},
	"large":         {"Enlarged preview", "拡大プレビュー"},
	"noBase":        {"The baseline directory was absent from Git. This review uses an empty baseline.", "Git に比較元のディレクトリがないため、比較元を空として扱いました。"},
	"incomplete":    {"Some previews are missing. Check the capture log.", "プレビューがそろっていません。撮影ログをご確認ください。"},
	"failed":        {"Couldn’t compare this preview. Check the source images and capture log.", "比較できませんでした。元の画像と撮影ログをご確認ください。"},
	"details":       {"Diagnostic details", "エラーの詳細"},
	"sidebar":       {"Preview list", "プレビュー一覧"},
	"toggleList":    {"Previews", "一覧"},
	"omitted":       {"unchanged previews omitted in compact PR report. Open index.html to view all.", "件の変更なしプレビューは縮小版では省略されています。すべて確認するには index.html を開いてください。"},
	"omittedFilter": {"Omitted", "省略画像"},
	"prShown":       {" images shown, ", "枚表示、"},
	"prOmitted":     {" omitted", "枚省略"},
	"prNoImages":    {"No eligible images", "表示対象の画像はありません"},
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
