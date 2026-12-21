package main

import (
	"encoding/json"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
)

func TestApplyDocumentPreview(t *testing.T) {
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}

	doc := &waE2E.DocumentMessage{}
	applyDocumentPreview(doc, jpeg, 17, 480, 640)
	if string(doc.GetJPEGThumbnail()) != string(jpeg) || doc.GetPageCount() != 17 || doc.GetThumbnailWidth() != 480 || doc.GetThumbnailHeight() != 640 {
		t.Fatalf("preview not applied: %+v", doc)
	}

	// Not a JPEG, too big, or empty: the thumbnail is ignored, the document still goes.
	for _, thumb := range [][]byte{[]byte("\x89PNG...."), append(append([]byte{}, jpeg...), make([]byte, maxDocumentPreviewBytes)...), nil} {
		d := &waE2E.DocumentMessage{}
		applyDocumentPreview(d, thumb, 0, 480, 640)
		if d.JPEGThumbnail != nil || d.ThumbnailWidth != nil || d.PageCount != nil {
			t.Fatalf("invalid preview applied: %+v", d)
		}
	}
	applyDocumentPreview(nil, jpeg, 1, 1, 1)
}

// The request fields come as JSON: JPEGThumbnail in base64 (like the other media endpoints).
func TestDocumentPreviewJSON(t *testing.T) {
	var body struct {
		JPEGThumbnail []byte
		PageCount     uint32
	}
	if err := json.Unmarshal([]byte(`{"JPEGThumbnail":"/9j/4AAQ","PageCount":3}`), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.JPEGThumbnail) == 0 || body.JPEGThumbnail[0] != 0xFF || body.PageCount != 3 {
		t.Fatalf("unexpected decode: %+v", body)
	}
}
