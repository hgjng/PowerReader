package store

import (
	"database/sql"
)

// NovelBookmark 小说书签（服务端存储，跨设备同步）
// ID 唯一标识（一章可多个书签）；Position 为章节内阅读位置（段落索引）
type NovelBookmark struct {
	ID           string `json:"id"`
	ChapterIndex int    `json:"chapterIndex"`
	ChapterTitle string `json:"chapterTitle"`
	Note         string `json:"note,omitempty"`
	Position     *int   `json:"position,omitempty"`
	Timestamp    int64  `json:"timestamp"`
}

// GetNovelBookmarks 获取某书全部书签（按章节、位置排序）。
// userID 为空字符串时表示单用户模式（与阅读进度一致）。
func GetNovelBookmarks(comicID string, userID string) ([]NovelBookmark, error) {
	rows, err := db.Query(`
		SELECT "id", "chapterIndex", "chapterTitle", "note", "position", "timestamp"
		FROM "NovelBookmark"
		WHERE "comicId" = ? AND "userId" = ?
		ORDER BY "chapterIndex", "position", "timestamp"
	`, comicID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookmarks := []NovelBookmark{}
	for rows.Next() {
		var b NovelBookmark
		var note sql.NullString
		var position sql.NullInt64
		if err := rows.Scan(&b.ID, &b.ChapterIndex, &b.ChapterTitle, &note, &position, &b.Timestamp); err != nil {
			return nil, err
		}
		if note.Valid {
			b.Note = note.String
		}
		if position.Valid {
			p := int(position.Int64)
			b.Position = &p
		}
		bookmarks = append(bookmarks, b)
	}
	return bookmarks, rows.Err()
}

// SaveNovelBookmarks 全量覆盖保存某书书签（事务内先删后插）。
func SaveNovelBookmarks(comicID, userID string, bookmarks []NovelBookmark) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`
		DELETE FROM "NovelBookmark" WHERE "comicId" = ? AND "userId" = ?
	`, comicID, userID); err != nil {
		return err
	}

	for _, b := range bookmarks {
		if b.ID == "" {
			continue // 缺 id 的数据不落库，避免脏数据
		}
		var position any
		if b.Position != nil {
			position = *b.Position
		}
		if _, err := tx.Exec(`
			INSERT INTO "NovelBookmark" ("comicId", "userId", "id", "chapterIndex", "chapterTitle", "note", "position", "timestamp")
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, comicID, userID, b.ID, b.ChapterIndex, b.ChapterTitle, b.Note, position, b.Timestamp); err != nil {
			return err
		}
	}
	return tx.Commit()
}
