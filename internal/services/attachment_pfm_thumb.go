package services

import (
	"os"
	"path/filepath"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
)

// PFM 侧缩略图的本地缓存。
//
// 为什么需要：图片存在 PFM 时，本地没有副本，thumb=true 完全靠 PFM。
// 而 PFM 的缩略图是「第一次有人要」才异步生成，生成之前它把**原图**吐回来
// （实测一张手机照片 2MB，缩略图只有 12KB），一次列表滚动就是几十 MB。
// 拿到字节后就地缩到 400px 存本地，之后再要这张图直接读几十 KB，不再走 PFM。
//
// 缓存键用 sha256（没有就退回 fileID），与原图内容一一对应，重传/换名都不会串。

// pfmThumbCacheLimit 超过这个体积就不缓存：说明既缩不了（webp 等）又不小，
// 存下来只是白占磁盘，下次照样得回源。
const pfmThumbCacheLimit = 512 << 10

// pfmThumbCachePath 缓存文件路径：data/thumbs/pfm/<hash 前两位>/<hash>.jpg
func pfmThumbCachePath(row *entity.AttachmentORM) string {
	if row == nil {
		return ""
	}
	key := derefStr(row.Sha256)
	if key == "" {
		key = derefStr(row.PfmFileId)
	}
	if len(key) < 2 {
		return ""
	}
	return filepath.Join(globals.DataDir, "thumbs", "pfm", key[:2], key+".jpg")
}

// loadPfmThumb 读本地缩略图缓存
func loadPfmThumb(row *entity.AttachmentORM) ([]byte, bool) {
	cachePath := pfmThumbCachePath(row)
	if cachePath == "" {
		return nil, false
	}
	data, err := os.ReadFile(cachePath)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

// cachePfmThumb 把从 PFM 取到的字节缩成缩略图并落本地，返回该回给客户端的字节。
//
// PFM 已经给的是缩略图（长边 400）时 makeThumbnail 会说「不用缩」，直接缓存原样；
// 给的是原图就现场缩。缩不了又太大（webp）就只回传、不缓存。
func cachePfmThumb(row *entity.AttachmentORM, data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	out := data
	if smaller, ok := makeThumbnail(data, attachmentThumbSide); ok {
		out = smaller
	}
	if len(out) > pfmThumbCacheLimit {
		return out
	}
	cachePath := pfmThumbCachePath(row)
	if cachePath == "" {
		return out
	}
	writeFileAtomic(cachePath, out)
	return out
}
