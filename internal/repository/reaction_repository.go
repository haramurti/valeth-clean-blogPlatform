package repository

import (
	"valeth-clean-blogPlatform/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresReactionRepository struct {
	Conn *gorm.DB
}

func NewPostgresReactionRepository(conn *gorm.DB) domain.ReactionRepository {
	return &postgresReactionRepository{conn}
}

func (r *postgresReactionRepository) Set(postID uint, visitor, kind string, on bool) error {
	if !on {
		return r.Conn.Where("post_id = ? AND visitor = ? AND kind = ?", postID, visitor, kind).Delete(&domain.Reaction{}).Error
	}
	return r.Conn.Clauses(clause.OnConflict{DoNothing: true}).Create(&domain.Reaction{PostID: postID, Visitor: visitor, Kind: kind}).Error
}

func (r *postgresReactionRepository) Stats(postIDs []uint, visitor string) (map[uint]domain.PostStats, error) {
	stats := make(map[uint]domain.PostStats, len(postIDs))
	if len(postIDs) == 0 {
		return stats, nil
	}
	var rows []struct {
		ID uint
		domain.PostStats
	}
	err := r.Conn.Raw(`SELECT p.id,
		COUNT(*) FILTER (WHERE r.kind = 'like') AS likes,
		COUNT(*) FILTER (WHERE r.kind = 'dislike') AS dislikes,
		COUNT(*) FILTER (WHERE r.kind = 'repost') AS reposts,
		(SELECT COUNT(*) FROM comments WHERE post_id = p.id) AS comments,
		COALESCE(BOOL_OR(r.kind = 'like' AND r.visitor = @visitor), false) AS liked,
		COALESCE(BOOL_OR(r.kind = 'dislike' AND r.visitor = @visitor), false) AS disliked,
		COALESCE(BOOL_OR(r.kind = 'repost' AND r.visitor = @visitor), false) AS reposted,
		COALESCE(BOOL_OR(r.kind = 'save' AND r.visitor = @visitor), false) AS saved
		FROM posts p LEFT JOIN post_reactions r ON r.post_id = p.id
		WHERE p.id IN @ids GROUP BY p.id`, map[string]any{"visitor": visitor, "ids": postIDs}).Scan(&rows).Error
	for _, row := range rows {
		stats[row.ID] = row.PostStats
	}
	return stats, err
}

func (r *postgresReactionRepository) SavedPostIDs(visitor string) ([]uint, error) {
	var ids []uint
	err := r.Conn.Model(&domain.Reaction{}).Where("visitor = ? AND kind = ?", visitor, domain.ReactionSave).
		Order("created_at DESC").Pluck("post_id", &ids).Error
	return ids, err
}
