package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nowen-reader/nowen-reader/internal/store"
)

// NovelBookmarkHandler 小说书签 API（服务端存储，跨设备同步）
type NovelBookmarkHandler struct{}

func NewNovelBookmarkHandler() *NovelBookmarkHandler { return &NovelBookmarkHandler{} }

// GET /api/comics/:id/bookmarks — 获取该书全部书签
func (h *NovelBookmarkHandler) List(c *gin.Context) {
	id := c.Param("id")
	if err := checkComicAccess(c, id); err != nil {
		return
	}
	bookmarks, err := store.GetNovelBookmarks(id, getUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load bookmarks"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"bookmarks": bookmarks})
}

// PUT /api/comics/:id/bookmarks — 全量覆盖保存书签
func (h *NovelBookmarkHandler) Save(c *gin.Context) {
	id := c.Param("id")
	if err := checkComicAccess(c, id); err != nil {
		return
	}
	var body struct {
		Bookmarks []store.NovelBookmark `json:"bookmarks"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if body.Bookmarks == nil {
		body.Bookmarks = []store.NovelBookmark{}
	}
	if err := store.SaveNovelBookmarks(id, getUserID(c), body.Bookmarks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save bookmarks"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
