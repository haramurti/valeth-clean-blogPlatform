package domain

import "time"

const (
	ReactionLike    = "like"
	ReactionDislike = "dislike"
	ReactionSave    = "save"
	ReactionRepost  = "repost"
)

// Reaction adalah satu pilihan (like, bookmark, dst.) dari satu browser di satu tulisan
type Reaction struct {
	PostID    uint   `gorm:"primaryKey;autoIncrement:false"`
	Visitor   string `gorm:"primaryKey;size:36"` // ID acak dari cookie, bukan data orangnya
	Kind      string `gorm:"primaryKey;size:8"`
	CreatedAt time.Time
}

func (Reaction) TableName() string { return "post_reactions" }

// PostStats adalah angka di bawah tulisan, plus pilihan browser yang lagi buka
type PostStats struct {
	Likes, Dislikes, Reposts, Comments int64
	Liked, Disliked, Reposted, Saved   bool
}

type ReactionRepository interface {
	Set(postID uint, visitor, kind string, on bool) error
	Stats(postIDs []uint, visitor string) (map[uint]PostStats, error)
	SavedPostIDs(visitor string) ([]uint, error) // yang terakhir disimpan duluan
}
