package service

import (
	"bytes"
	"mime/multipart"
	"strings"
	"testing"
)

func TestVideoUploadChecksContentBeforeStorage(t *testing.T) {
	_, _, err := readMediaData(bytes.NewReader([]byte("<html>not a video</html>")), &multipart.FileHeader{Filename: "fake.mp4", Size: 25}, ".mp4", defaultMediaUploadPolicy())
	if err == nil || !strings.Contains(err.Error(), "内容") {
		t.Fatalf("expected video content validation error, got %v", err)
	}
}
func TestVideoUploadSizeLimit(t *testing.T) {
	_, _, err := readMediaData(bytes.NewReader(nil), &multipart.FileHeader{Filename: "large.webm", Size: 100*1024*1024 + 1}, ".webm", defaultMediaUploadPolicy())
	if err == nil || !strings.Contains(err.Error(), "100MB") {
		t.Fatalf("expected video size validation, got %v", err)
	}
}

func TestReadMediaData(t *testing.T) {
	mp4 := make([]byte, 32)
	mp4[3] = 32
	copy(mp4[4:], "ftypisom")
	copy(mp4[16:], "isommp42")
	for _, tc := range []struct {
		name  string
		data  []byte
		video bool
	}{
		{"clip.MP4", mp4, true},
		{"clip.webm", []byte{0x1a, 0x45, 0xdf, 0xa3, 0, 0, 0, 0}, true},
		{"photo.png", []byte("legacy image bytes"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, video, err := readMediaData(bytes.NewReader(tc.data), &multipart.FileHeader{Filename: tc.name, Size: int64(len(tc.data))}, strings.ToLower(getExt(tc.name)), defaultMediaUploadPolicy())
			if err != nil || video != tc.video || !bytes.Equal(got, tc.data) {
				t.Fatalf("unexpected data=%x video=%v error=%v", got, video, err)
			}
		})
	}
	for _, tc := range []struct {
		name string
		data []byte
		size int64
	}{
		{"empty.mp4", nil, 0},
		{"mismatch.webm", mp4, 32},
		{"image.png", nil, 5*1024*1024 + 1},
		{"file.svg", []byte("<svg/>"), 6},
		{"misleading.png", bytes.Repeat([]byte{1}, 5*1024*1024+1), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := readMediaData(bytes.NewReader(tc.data), &multipart.FileHeader{Filename: tc.name, Size: tc.size}, strings.ToLower(getExt(tc.name)), defaultMediaUploadPolicy())
			if err == nil {
				t.Fatal("invalid upload accepted")
			}
		})
	}
}

func TestSavedUploadPolicy(t *testing.T) {
	policy, err := mediaUploadPolicy(map[string]string{
		"upload_max_size": "2097152", "upload_video_max_size": "209715200", "upload_allowed_types": `["png","jpeg"]`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if policy.ImageMaxSize != 2097152 || policy.VideoMaxSize != 209715200 || policy.RequestLimit() != 210763776 {
		t.Fatalf("saved limits not applied: %#v", policy)
	}
	if _, _, err := readMediaData(bytes.NewReader(nil), &multipart.FileHeader{Filename: "big.webm", Size: 209715201}, ".webm", policy); err == nil {
		t.Fatal("configured video size was not enforced")
	}
	if _, _, err := readMediaData(bytes.NewReader([]byte("image")), &multipart.FileHeader{Filename: "photo.gif", Size: 5}, ".gif", policy); err == nil {
		t.Fatal("disabled image format was accepted")
	}
	for _, raw := range []string{"0", "-1", "invalid", "9223372036854775807"} {
		if err := validateUploadConfig(map[string]string{"upload_video_max_size": raw}); err == nil {
			t.Fatalf("invalid video limit accepted: %s", raw)
		}
	}
}
