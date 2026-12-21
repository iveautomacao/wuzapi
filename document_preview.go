package main

import (
	"bytes"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// maxDocumentPreviewBytes caps the caller-provided first-page thumbnail. WhatsApp
// clients keep these small (a few KB to ~60 KB); anything bigger is ignored.
const maxDocumentPreviewBytes = 100 * 1024

// applyDocumentPreview adds the optional first-page preview (JPEG) and page count
// that WhatsApp clients show on document bubbles (e.g. PDFs). Invalid or
// oversized thumbnails are ignored so the document is still sent.
func applyDocumentPreview(doc *waE2E.DocumentMessage, thumbnail []byte, pageCount, width, height uint32) {
	if doc == nil {
		return
	}
	if len(thumbnail) > 0 && len(thumbnail) <= maxDocumentPreviewBytes && bytes.HasPrefix(thumbnail, []byte{0xFF, 0xD8, 0xFF}) {
		doc.JPEGThumbnail = thumbnail
		if width > 0 && height > 0 && width <= 4096 && height <= 4096 {
			doc.ThumbnailWidth = proto.Uint32(width)
			doc.ThumbnailHeight = proto.Uint32(height)
		}
	}
	if pageCount > 0 && pageCount <= 100000 {
		doc.PageCount = proto.Uint32(pageCount)
	}
}
