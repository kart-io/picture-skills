package api

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

const maxAvatarSize = 2 << 20

// uploadAvatar accepts the temporary file returned by chooseAvatar and stores a
// durable URL for the currently authenticated miniapp user.
func (s *Server) uploadAvatar(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarSize+(1<<20))
	h, err := c.FormFile("file")
	if err != nil || h.Size == 0 || h.Size > maxAvatarSize {
		fail(c, 400, "VALIDATION_ERROR", "头像文件需小于 2MB")
		return
	}
	f, err := h.Open()
	if err != nil {
		fail(c, 400, "VALIDATION_ERROR", "头像文件无法读取")
		return
	}
	defer f.Close()
	head := make([]byte, 512)
	n, err := f.Read(head)
	if err != nil && err != io.EOF {
		fail(c, 400, "VALIDATION_ERROR", "头像文件无法读取")
		return
	}
	ext := ""
	switch http.DetectContentType(head[:n]) {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	}
	if ext == "" {
		fail(c, 400, "VALIDATION_ERROR", "仅支持 JPG、PNG、WebP 头像")
		return
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		fail(c, 500, "INTERNAL_ERROR", "头像上传失败")
		return
	}
	dir := filepath.Join(s.Config.UploadDir, "avatars")
	if err = os.MkdirAll(dir, 0750); err != nil {
		fail(c, 500, "INTERNAL_ERROR", "头像存储不可用")
		return
	}
	random := make([]byte, 16)
	if _, err = rand.Read(random); err != nil {
		fail(c, 500, "INTERNAL_ERROR", "头像上传失败")
		return
	}
	name := hex.EncodeToString(random) + ext
	path := filepath.Join(dir, name)
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0640)
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "头像存储失败")
		return
	}
	size, copyErr := io.CopyN(out, f, maxAvatarSize+1)
	closeErr := out.Close()
	if (copyErr != nil && copyErr != io.EOF) || closeErr != nil || size == 0 || size > maxAvatarSize {
		_ = os.Remove(path)
		fail(c, 400, "VALIDATION_ERROR", "头像文件需小于 2MB")
		return
	}
	base := strings.TrimRight(s.Config.PublicBaseURL, "/")
	if base == "" {
		base = "http://" + c.Request.Host
	}
	avatarURL := base + "/uploads/avatars/" + name
	result := s.DB.Model(&User{}).Where("id = ?", c.GetUint64("userID")).Update("avatar_url", avatarURL)
	if result.Error != nil || result.RowsAffected != 1 {
		_ = os.Remove(path)
		fail(c, 500, "INTERNAL_ERROR", "保存头像失败")
		return
	}
	ok(c, gin.H{"avatar_url": avatarURL})
}
