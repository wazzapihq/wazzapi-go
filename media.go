package wazzapi

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// MediaDownloadResult is decrypted WhatsApp media.
type MediaDownloadResult struct {
	Content  []byte
	Mimetype string
	FileName string
	FileSize int
}

type DownloadMediaOptions struct {
	// FileSHA256 is the base64 SHA-256 of the plaintext, from the message.
	FileSHA256 string
	// FileEncSHA256 is the base64 SHA-256 of the encrypted CDN body.
	FileEncSHA256 string
	FileName      string
	HTTPClient    *http.Client
}

func mediaInfo(mimetype string) []byte {
	mt := strings.ToLower(mimetype)
	switch {
	case strings.HasPrefix(mt, "image/"):
		return []byte("WhatsApp Image Keys")
	case strings.HasPrefix(mt, "video/"):
		return []byte("WhatsApp Video Keys")
	case strings.HasPrefix(mt, "audio/"):
		return []byte("WhatsApp Audio Keys")
	}
	return []byte("WhatsApp Document Keys")
}

// DecryptMedia decrypts a WhatsApp media blob: HKDF-SHA256 key expansion,
// a 10-byte HMAC-SHA256 tag check, then AES-256-CBC with PKCS#7 padding.
func DecryptMedia(mediaKeyBase64 string, encrypted []byte, mimetype string) ([]byte, error) {
	if len(encrypted) < 10 {
		return nil, &MediaError{"encrypted data too short"}
	}
	mediaKey, err := base64.StdEncoding.DecodeString(mediaKeyBase64)
	if err != nil || len(mediaKey) == 0 {
		return nil, &MediaError{"invalid media_key base64"}
	}
	expanded, err := hkdf.Key(sha256.New, mediaKey, nil, string(mediaInfo(mimetype)), 112)
	if err != nil {
		return nil, &MediaError{err.Error()}
	}
	iv, aesKey, macKey := expanded[:16], expanded[16:48], expanded[48:80]
	ciphertext, tag := encrypted[:len(encrypted)-10], encrypted[len(encrypted)-10:]

	mac := hmac.New(sha256.New, macKey)
	mac.Write(iv)
	mac.Write(ciphertext)
	if !hmac.Equal(mac.Sum(nil)[:10], tag) {
		return nil, &MediaError{"MAC verification failed: media may be corrupted or media_key is wrong"}
	}
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, &MediaError{"ciphertext is not a whole number of AES blocks"}
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, &MediaError{err.Error()}
	}
	plain := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, ciphertext)

	pad := int(plain[len(plain)-1])
	if pad == 0 || pad > aes.BlockSize || pad > len(plain) || !bytes.Equal(plain[len(plain)-pad:], bytes.Repeat([]byte{byte(pad)}, pad)) {
		return nil, &MediaError{"invalid PKCS7 padding"}
	}
	return plain[:len(plain)-pad], nil
}

// DownloadMedia fetches encrypted media from the WhatsApp CDN, checks the
// optional hashes, and decrypts it.
func DownloadMedia(ctx context.Context, mediaURL, mediaKey, mimetype string, opts *DownloadMediaOptions) (*MediaDownloadResult, error) {
	if opts == nil {
		opts = &DownloadMediaOptions{}
	}
	client := opts.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mediaURL, nil)
	if err != nil {
		return nil, &MediaError{"invalid media URL: " + err.Error()}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, &MediaError{"CDN fetch error: " + err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, &MediaError{fmt.Sprintf("CDN fetch failed: %d", resp.StatusCode)}
	}
	encrypted, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &MediaError{"CDN read error: " + err.Error()}
	}
	if err := checkSHA256(encrypted, opts.FileEncSHA256, "file_enc_sha256 mismatch: CDN returned wrong data"); err != nil {
		return nil, err
	}
	plain, err := DecryptMedia(mediaKey, encrypted, mimetype)
	if err != nil {
		return nil, err
	}
	if err := checkSHA256(plain, opts.FileSHA256, "file_sha256 mismatch after decryption"); err != nil {
		return nil, err
	}
	name := opts.FileName
	if name == "" {
		name = "media"
	}
	return &MediaDownloadResult{Content: plain, Mimetype: mimetype, FileName: name, FileSize: len(plain)}, nil
}

func checkSHA256(data []byte, expectedBase64, message string) error {
	if expectedBase64 == "" {
		return nil
	}
	expected, err := base64.StdEncoding.DecodeString(expectedBase64)
	sum := sha256.Sum256(data)
	if err != nil || !hmac.Equal(sum[:], expected) {
		return &MediaError{message}
	}
	return nil
}
