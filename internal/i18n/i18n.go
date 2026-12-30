// Package i18n nyimpen teks tampilan dan terjemahan tulisan per bahasa.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed posts/*.json
var files embed.FS

// Text isinya teks tampilan yang dipakai template
type Text struct {
	Home, Archive, ReadMore, AllPosts, Empty string
	Tags, Categories, About, Search          string
	Uncategorized, SearchPlaceholder         string
	NoResults, AboutBody, AboutCode          string
	Words, Minutes                           string // format, isinya satu angka
	Untranslated                             string
	Delete, DeleteConfirm, DeleteFailed      string
}

// Translation adalah versi terjemahan satu tulisan
type Translation struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type Lang struct {
	Tag           string // buat atribut lang di HTML
	Label         string // tulisan di tombol bahasa
	Prefix        string // awalan URL, kosong buat bahasa utama
	ExcerptLength int
	Text          Text
	Posts         map[uint]Translation // nil buat bahasa utama
}

// Languages: yang pertama adalah bahasa utama
var Languages = []*Lang{
	{
		Tag: "id", Label: "ID", ExcerptLength: 300,
		Text: Text{
			Home: "Home", Archive: "Arsip", ReadMore: "Baca selengkapnya...", AllPosts: "Semua tulisan", Empty: "Belum ada tulisan.",
			Tags: "Tag", Categories: "Kategori", About: "Tentang", Search: "Cari",
			Uncategorized: "Tanpa kategori", SearchPlaceholder: "Cari tulisan", NoResults: "Nggak ketemu.",
			AboutBody: "Halo, gua Neval. Di sini gua nulis jurnal, cerita sehari-hari, dan catatan soal ngoding.", AboutCode: "Kode blog ini di GitHub",
			Words: "%d kata", Minutes: "%d menit baca",
			Delete: "Hapus tulisan", DeleteConfirm: "Yakin mau hapus tulisan ini? Gak bisa balik lho.", DeleteFailed: "Gagal hapus: ",
		},
	},
	{
		Tag: "en", Label: "EN", Prefix: "/en", ExcerptLength: 300,
		Text: Text{
			Home: "Home", Archive: "Archives", ReadMore: "Read more...", AllPosts: "All posts", Empty: "No posts yet.",
			Tags: "Tags", Categories: "Categories", About: "About", Search: "Search",
			Uncategorized: "Uncategorized", SearchPlaceholder: "Search posts", NoResults: "Nothing found.",
			AboutBody: "Hi, I'm Neval. This is where I write my journal, everyday stories, and notes about coding.", AboutCode: "This blog's code on GitHub",
			Words: "%d words", Minutes: "%d min read", Untranslated: "This post hasn't been translated yet. Here is the original.",
			Delete: "Delete post", DeleteConfirm: "Delete this post? This can't be undone.", DeleteFailed: "Couldn't delete: ",
		},
		Posts: mustLoad("en"),
	},
	{
		Tag: "zh-CN", Label: "ZH", Prefix: "/zh", ExcerptLength: 150,
		Text: Text{
			Home: "首页", Archive: "归档", ReadMore: "阅读全文...", AllPosts: "全部文章", Empty: "还没有文章。",
			Tags: "标签", Categories: "分类", About: "关于", Search: "搜索",
			Uncategorized: "未分类", SearchPlaceholder: "搜索文章", NoResults: "没有找到相关文章。",
			AboutBody: "你好，我是 Neval。我在这里写日记、日常故事和编程笔记。", AboutCode: "本站源代码（GitHub）",
			Words: "%d 字", Minutes: "阅读约 %d 分钟", Untranslated: "本文尚未翻译，以下为原文。",
			Delete: "删除文章", DeleteConfirm: "确定要删除这篇文章吗？删除后无法恢复。", DeleteFailed: "删除失败：",
		},
		Posts: mustLoad("zh"),
	},
	{
		Tag: "ja", Label: "JA", Prefix: "/ja", ExcerptLength: 150,
		Text: Text{
			Home: "ホーム", Archive: "記事一覧", ReadMore: "続きを読む...", AllPosts: "すべての記事", Empty: "まだ記事がありません。",
			Tags: "タグ", Categories: "分類", About: "自己紹介", Search: "検索",
			Uncategorized: "未分類", SearchPlaceholder: "記事を検索", NoResults: "見つかりませんでした。",
			AboutBody: "こんにちは、Neval です。ここには日記や日々の出来事、プログラミングのメモを書いています。", AboutCode: "このブログのソースコード（GitHub）",
			Words: "%d 文字", Minutes: "約 %d 分で読めます", Untranslated: "この記事はまだ翻訳されていません。以下は原文です。",
			Delete: "記事を削除", DeleteConfirm: "この記事を削除しますか？元に戻せません。", DeleteFailed: "削除に失敗しました：",
		},
		Posts: mustLoad("ja"),
	},
}

func mustLoad(name string) map[uint]Translation {
	data, err := files.ReadFile("posts/" + name + ".json")
	if err != nil {
		panic(err)
	}
	var posts map[uint]Translation
	if err := json.Unmarshal(data, &posts); err != nil {
		panic(fmt.Errorf("terjemahan %s: %w", name, err))
	}
	return posts
}
