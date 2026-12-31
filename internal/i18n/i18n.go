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
	Home, Archive, AllPosts, Empty          string
	Tags, Categories, About, Search         string
	Uncategorized, SearchPlaceholder        string
	NoResults, AboutBody, AboutCode         string
	Words, Minutes                          string // format, isinya satu angka
	Untranslated                            string
	By                                      string
	Kaizen, Close                           string
	Menu                                    string
	Seeing, SeeingAs, Author                string // baris di atas nama penulis
	Contents, Popular, Recommended          string
	MessageTitle, MessagePlaceholder        string
	MessageName, MessageSend                string
	MessageSent, MessageFailed              string
	Blogs, Journal                          string
	MoodFill, MoodGood, MoodAll             string
	Comments, CommentPlaceholder, Anonymous string
	Like, Bookmark, Saved, SavedEmpty       string
	Repost, Dislike, More, CopyLink, Copied string
	Write, Edit, EditProfile, EditGrid      string // cuma kelihatan pemilik blog
	Delete, DeleteConfirm                   string
	VoteTitle, VoteUp, VoteDown, VoteFailed string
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
	Kaizen        []string             // kalimat di banner kuning, ganti tiap hari
	Moods         [5]string            // dari buruk sampai keren
	Posts         map[uint]Translation // nil buat bahasa utama
}

// Languages: yang pertama adalah bahasa utama
var Languages = []*Lang{
	{
		Tag: "id", Label: "ID", ExcerptLength: 120,
		Moods: [5]string{"Buruk", "Berat", "Biasa", "Baik", "Keren"},
		Kaizen: []string{
			"Jadi 1% lebih baik tiap hari. Setahun lagi hasilnya 37 kali lipat.",
			"Nggak usah langsung jago. Cukup 1% lebih baik dari kemarin.",
			"Langkah kecil yang diulang ngalahin niat besar yang ditunda.",
			"Lagi capek? 1% aja dulu hari ini. Besok lanjut lagi.",
			"Saingan lu cuma diri lu yang kemarin.",
		},
		Text: Text{
			Kaizen: "Kaizen", Close: "Tutup",
			Home: "Home", Archive: "Arsip", AllPosts: "Semua tulisan", Empty: "Belum ada tulisan.",
			Tags: "Tag", Categories: "Kategori", About: "Tentang", Search: "Cari",
			Uncategorized: "Tanpa kategori", SearchPlaceholder: "Cari tulisan", NoResults: "Nggak ketemu.",
			AboutBody: "Halo, gua Neval. Di sini gua nulis jurnal, cerita sehari-hari, dan catatan soal ngoding.", AboutCode: "Kode blog ini di GitHub",
			Words: "%d kata", Minutes: "%d menit baca",
			MoodAll: "Semua hari", MoodFill: "Isi hari ini", MoodGood: "Hal yang gua suka hari itu",
			Blogs: "Random Blogs", Journal: "Journal",
			Menu: "Menu", Seeing: "You are seeing", SeeingAs: "as the", Author: "author",
			Repost: "Bagikan", Dislike: "Kurang suka", More: "Lainnya", CopyLink: "Salin link", Copied: "Link udah disalin",
			Like: "Suka", Bookmark: "Simpan", Saved: "Tersimpan", SavedEmpty: "Belum ada yang disimpan. Pencet ikon bookmark di tulisan buat nyimpen di sini.",
			Comments: "Komentar", CommentPlaceholder: "Tulis komentar...", Anonymous: "Anonim", Write: "Tulis", Edit: "Edit", EditProfile: "Edit profil", EditGrid: "Edit kotak", Delete: "Hapus", DeleteConfirm: "Hapus komentar ini? Ini nggak bisa dibatalin.",
			VoteTitle: "Setuju sama profil ini?", VoteUp: "Setuju", VoteDown: "Nggak setuju", VoteFailed: "Gagal. Coba lagi nanti ya.",
			By: "oleh", Contents: "Daftar isi", Popular: "Cho Chang's Most Popular", Recommended: "Recommended by author", MessageTitle: "Tulis apa aja buat Cho Chang", MessagePlaceholder: "Just start writing", MessageName: "Nama, boleh kosong", MessageSend: "Kirim", MessageSent: "Udah kekirim, makasih!", MessageFailed: "Gagal ngirim. Coba lagi nanti ya.",
		},
	},
	{
		Tag: "en", Label: "EN", Prefix: "/en", ExcerptLength: 120,
		Moods: [5]string{"Bad", "Heavy", "Okay", "Good", "Great"},
		Kaizen: []string{
			"Get 1% better every day. In a year, that adds up to 37 times.",
			"You don't have to be great today. Just 1% better than yesterday.",
			"Small steps you repeat beat big plans you postpone.",
			"Tired? Do just 1% today. Pick it up again tomorrow.",
			"The only person to beat is who you were yesterday.",
		},
		Text: Text{
			Kaizen: "Kaizen", Close: "Close",
			Home: "Home", Archive: "Archives", AllPosts: "All posts", Empty: "No posts yet.",
			Tags: "Tags", Categories: "Categories", About: "About", Search: "Search",
			Uncategorized: "Uncategorized", SearchPlaceholder: "Search posts", NoResults: "Nothing found.",
			AboutBody: "Hi, I'm Neval. This is where I write my journal, everyday stories, and notes about coding.", AboutCode: "This blog's code on GitHub",
			Words: "%d words", Minutes: "%d min read", Untranslated: "This post hasn't been translated yet. Here is the original.",
			MoodAll: "All days", MoodFill: "Fill in today", MoodGood: "Things I liked that day",
			Blogs: "Random Blogs", Journal: "Journal",
			Menu: "Menu", Seeing: "You are seeing", SeeingAs: "as the", Author: "author",
			Repost: "Share", Dislike: "Not for me", More: "More", CopyLink: "Copy link", Copied: "Link copied",
			Like: "Like", Bookmark: "Save", Saved: "Saved", SavedEmpty: "Nothing saved yet. Press the bookmark icon on a post to keep it here.",
			Comments: "Comments", CommentPlaceholder: "Write a comment...", Anonymous: "Anonymous", Write: "Write", Edit: "Edit", EditProfile: "Edit profile", EditGrid: "Edit grid", Delete: "Delete", DeleteConfirm: "Delete this comment? This can't be undone.",
			VoteTitle: "Agree with this profile?", VoteUp: "Agree", VoteDown: "Disagree", VoteFailed: "Failed. Please try again later.",
			By: "by", Contents: "Contents", Popular: "Cho Chang's Most Popular", Recommended: "Recommended by author", MessageTitle: "Write anything to Cho Chang", MessagePlaceholder: "Just start writing", MessageName: "Name, optional", MessageSend: "Send", MessageSent: "Sent, thank you!", MessageFailed: "Couldn't send. Please try again later.",
		},
		Posts: mustLoad("en"),
	},
	{
		Tag: "zh-CN", Label: "ZH", Prefix: "/zh", ExcerptLength: 60,
		Moods: [5]string{"很糟", "沉重", "一般", "不错", "很棒"},
		Kaizen: []string{
			"每天进步 1%，一年后就是 37 倍。",
			"不必一下子就很厉害，比昨天好 1% 就够了。",
			"反复迈出的小步，胜过一再推迟的大计划。",
			"累了吗？今天只做 1%，明天再继续。",
			"你唯一的对手，是昨天的自己。",
		},
		Text: Text{
			Kaizen: "改善", Close: "关闭",
			Home: "首页", Archive: "归档", AllPosts: "全部文章", Empty: "还没有文章。",
			Tags: "标签", Categories: "分类", About: "关于", Search: "搜索",
			Uncategorized: "未分类", SearchPlaceholder: "搜索文章", NoResults: "没有找到相关文章。",
			AboutBody: "你好，我是 Neval。我在这里写日记、日常故事和编程笔记。", AboutCode: "本站源代码（GitHub）",
			Words: "%d 字", Minutes: "阅读约 %d 分钟", Untranslated: "本文尚未翻译，以下为原文。",
			MoodAll: "所有日子", MoodFill: "记录今天", MoodGood: "那天喜欢的事",
			Blogs: "随便写写", Journal: "日记",
			Menu: "菜单", Seeing: "你正在看", SeeingAs: "，本站", Author: "作者",
			Repost: "分享", Dislike: "不感兴趣", More: "更多", CopyLink: "复制链接", Copied: "链接已复制",
			Like: "喜欢", Bookmark: "收藏", Saved: "收藏", SavedEmpty: "还没有收藏。点击文章下方的书签图标即可收藏。",
			Comments: "评论", CommentPlaceholder: "写下你的评论…", Anonymous: "匿名", Write: "写文章", Edit: "编辑", EditProfile: "编辑资料", EditGrid: "编辑格子", Delete: "删除", DeleteConfirm: "要删除这条评论吗？此操作无法撤销。",
			VoteTitle: "你同意这份档案吗？", VoteUp: "同意", VoteDown: "不同意", VoteFailed: "失败了，请稍后再试。",
			By: "作者", Contents: "目录", Popular: "Cho Chang 最受欢迎", Recommended: "作者推荐", MessageTitle: "给 Cho Chang 写点什么", MessagePlaceholder: "随便写点什么", MessageName: "名字（可不填）", MessageSend: "发送", MessageSent: "已发送，谢谢！", MessageFailed: "发送失败，请稍后再试。",
		},
		Posts: mustLoad("zh"),
	},
	{
		Tag: "ja", Label: "JA", Prefix: "/ja", ExcerptLength: 60,
		Moods: [5]string{"最悪", "しんどい", "ふつう", "良い", "最高"},
		Kaizen: []string{
			"毎日 1% の改善。1年後には 37 倍になる。",
			"いきなり上手くならなくていい。昨日より 1% 良くなれば十分。",
			"続ける小さな一歩は、先延ばしの大きな計画に勝る。",
			"疲れた日は 1% だけ。続きはまた明日。",
			"競う相手は、昨日の自分だけ。",
		},
		Text: Text{
			Kaizen: "改善", Close: "閉じる",
			Home: "ホーム", Archive: "記事一覧", AllPosts: "すべての記事", Empty: "まだ記事がありません。",
			Tags: "タグ", Categories: "分類", About: "自己紹介", Search: "検索",
			Uncategorized: "未分類", SearchPlaceholder: "記事を検索", NoResults: "見つかりませんでした。",
			AboutBody: "こんにちは、Neval です。ここには日記や日々の出来事、プログラミングのメモを書いています。", AboutCode: "このブログのソースコード（GitHub）",
			Words: "%d 文字", Minutes: "約 %d 分で読めます", Untranslated: "この記事はまだ翻訳されていません。以下は原文です。",
			MoodAll: "すべての日", MoodFill: "今日を記録", MoodGood: "その日のよかったこと",
			Blogs: "雑記", Journal: "日記",
			Menu: "メニュー", Seeing: "表示中：", SeeingAs: "、このブログの", Author: "著者",
			Repost: "共有", Dislike: "興味なし", More: "その他", CopyLink: "リンクをコピー", Copied: "リンクをコピーしました",
			Like: "いいね", Bookmark: "保存", Saved: "保存済み", SavedEmpty: "保存した記事はまだありません。記事のブックマークを押すとここに保存されます。",
			Comments: "コメント", CommentPlaceholder: "コメントを書く…", Anonymous: "匿名", Write: "書く", Edit: "編集", EditProfile: "プロフィールを編集", EditGrid: "グリッドを編集", Delete: "削除", DeleteConfirm: "このコメントを削除しますか？元に戻せません。",
			VoteTitle: "このプロフィール、どう思う？", VoteUp: "そう思う", VoteDown: "違うと思う", VoteFailed: "失敗しました。後でもう一度お試しください。",
			By: "著者", Contents: "目次", Popular: "Cho Chang の人気記事", Recommended: "著者のおすすめ", MessageTitle: "Cho Chang に何でも書いてください", MessagePlaceholder: "とりあえず書いてみる", MessageName: "名前（任意）", MessageSend: "送信", MessageSent: "送信しました。ありがとうございます！", MessageFailed: "送信できませんでした。後でもう一度お試しください。",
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
